package backup

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// DefaultPauseLimit est la durée maximale d'une pause sans réglage propre à
// l'application (ADR-0020).
const DefaultPauseLimit = 60 * time.Second

// Errors.
var (
	// ErrAlreadyFrozen : l'application est déjà figée par une autre opération.
	ErrAlreadyFrozen = errors.New("application déjà figée")
	// ErrNothingToFreeze : aucun conteneur de l'application ne tourne.
	ErrNothingToFreeze = errors.New("aucun conteneur en marche à figer")
	// ErrPauseExpired : la pause a dépassé sa durée maximale, et l'application
	// est repartie. La copie faite pendant la pause doit être abandonnée.
	ErrPauseExpired = errors.New("la pause a dépassé sa durée maximale : l'application est repartie")
	// ErrStopped : ForgeNet s'arrête, aucune nouvelle pause n'est acceptée.
	ErrStopped = errors.New("arrêt en cours : aucune nouvelle pause")
)

// Containers fige et libère les conteneurs : *docker.Engine.
type Containers interface {
	StackContainers(ctx context.Context, project string) ([]orchestrator.StackContainer, error)
	Pause(ctx context.Context, id string) error
	// Unpause ne renvoie pas d'erreur pour un conteneur qui n'est plus figé ou
	// qui a disparu.
	Unpause(ctx context.Context, id string) error
}

// Réglages de la reprise : elle doit aboutir même si l'appelant abandonne.
const (
	releaseTimeout  = 30 * time.Second
	releaseAttempts = 3
	releaseBackoff  = time.Second
	recoverRetry    = 10 * time.Second
)

// Freezer fige une application le temps du second passage d'une sauvegarde,
// et garantit qu'elle repart : à la fin de la copie, à l'échéance de la pause,
// à l'arrêt de ForgeNet, ou à son démarrage s'il a été interrompu.
type Freezer struct {
	containers   Containers
	settings     store.BackupStore
	logger       zerolog.Logger
	defaultLimit time.Duration
	now          func() time.Time
	backoff      time.Duration
	retry        time.Duration

	mu     sync.Mutex
	active map[string]*Freeze
	// recovering : applications que Recover est en train de libérer.
	recovering map[string]bool
	// retrying : une libération est relancée en arrière-plan après une
	// reprise ratée ; background attend sa fin à l'arrêt.
	retrying   bool
	background sync.WaitGroup

	started  chan struct{}
	done     chan struct{}
	stop     chan struct{}
	stopOnce sync.Once
}

// FreezerOption règle le Freezer.
type FreezerOption func(*Freezer)

// WithDefaultPauseLimit remplace la durée maximale par défaut, pour les tests.
func WithDefaultPauseLimit(d time.Duration) FreezerOption {
	return func(f *Freezer) { f.defaultLimit = d }
}

// WithClock remplace l'horloge des dates notées en base, pour les tests.
func WithClock(now func() time.Time) FreezerOption {
	return func(f *Freezer) { f.now = now }
}

// WithRetryDelays remplace les attentes entre deux essais de reprise, et entre
// deux essais de la libération au démarrage, pour les tests.
func WithRetryDelays(release, recovery time.Duration) FreezerOption {
	return func(f *Freezer) { f.backoff, f.retry = release, recovery }
}

// NewFreezer prépare le Freezer. Start libère les applications restées figées.
func NewFreezer(c Containers, s store.BackupStore, logger zerolog.Logger, opts ...FreezerOption) *Freezer {
	f := &Freezer{
		containers:   c,
		settings:     s,
		logger:       logger,
		defaultLimit: DefaultPauseLimit,
		now:          func() time.Time { return time.Now().UTC() },
		backoff:      releaseBackoff,
		retry:        recoverRetry,
		active:       make(map[string]*Freeze),
		recovering:   make(map[string]bool),
		started:      make(chan struct{}),
		done:         make(chan struct{}),
		stop:         make(chan struct{}),
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// Freeze fige les conteneurs en marche de l'application, ceux qui dépendent
// d'un autre service avant lui. La pause est notée en base avant de figer quoi
// que ce soit. Au-delà de la durée maximale, l'application repart seule et
// Expired est fermé.
func (f *Freezer) Freeze(ctx context.Context, projectID string) (*Freeze, error) {
	if !deploy.ValidProjectID(projectID) {
		return nil, fmt.Errorf("%w : projet %q", orchestrator.ErrInvalidArgument, projectID)
	}
	limit, err := f.limit(ctx, projectID)
	if err != nil {
		return nil, err
	}
	all, err := f.containers.StackContainers(ctx, deploy.StackName(projectID))
	if err != nil {
		return nil, err
	}
	order := pauseOrder(all)
	if len(order) == 0 {
		return nil, ErrNothingToFreeze
	}

	fz := &Freeze{
		freezer: f, projectID: projectID, containers: order, limit: limit,
		expired: make(chan struct{}), released: make(chan struct{}),
	}
	// fz.mu est tenu jusqu'à la fin de la mise en pause : un Resume ou une
	// échéance qui tombe pendant ce temps attend une pause complète, au lieu de
	// libérer des conteneurs que la boucle allait encore figer.
	fz.mu.Lock()
	defer fz.mu.Unlock()

	// La place est réservée avant tout : une seule pause par application, pas
	// pendant que Recover la libère, et plus aucune une fois l'arrêt commencé.
	f.mu.Lock()
	select {
	case <-f.stop:
		f.mu.Unlock()
		return nil, ErrStopped
	default:
	}
	if _, busy := f.active[projectID]; busy || f.recovering[projectID] {
		f.mu.Unlock()
		return nil, ErrAlreadyFrozen
	}
	f.active[projectID] = fz
	f.mu.Unlock()

	start := time.Now()
	now := f.now()
	pause := &store.AppPause{ProjectID: projectID, Containers: order, PausedAt: now, Deadline: now.Add(limit)}
	if err := f.settings.CreateAppPause(ctx, pause); err != nil {
		f.mu.Lock()
		delete(f.active, projectID)
		f.mu.Unlock()
		fz.state = resumed
		close(fz.released)
		if errors.Is(err, store.ErrConflict) {
			return nil, ErrAlreadyFrozen
		}
		return nil, err
	}

	// L'échéance part de la note : le temps passé à l'écrire est déduit.
	fz.timer = time.AfterFunc(max(limit-time.Since(start), 0), fz.expire)
	for _, id := range order {
		if err := f.containers.Pause(ctx, id); err != nil {
			// Tous repartent, pas seulement ceux déjà figés : une requête
			// expirée a pu laisser le démon figer ce conteneur. Unpause ne fait
			// rien sur un conteneur libre. La note est ensuite effacée.
			fz.state = resumed
			fz.timer.Stop()
			fz.err = fz.release(ctx)
			close(fz.released)
			return nil, errors.Join(fmt.Errorf("pause de %s : %w", projectID, err), fz.err)
		}
	}
	f.logger.Info().Str("project_id", projectID).Int("conteneurs", len(order)).Dur("limite", limit).Msg("application figée")
	return fz, nil
}

// limit renvoie la durée maximale de la pause de l'application.
func (f *Freezer) limit(ctx context.Context, projectID string) (time.Duration, error) {
	s, err := f.settings.GetBackupSettings(ctx, projectID)
	if errors.Is(err, store.ErrNotFound) {
		return f.defaultLimit, nil
	}
	if err != nil {
		return 0, err
	}
	return s.PauseLimit, nil
}

// pauseOrder garde les conteneurs en marche, rangés pour la pause : un service
// passe avant ceux dont il dépend, pour qu'aucun service figé plus tard
// n'attende une base déjà figée. Les égalités sont rangées par nom.
func pauseOrder(all []orchestrator.StackContainer) []string {
	byService := map[string][]string{}
	for _, c := range all {
		if c.State == orchestrator.StateRunning {
			byService[c.Service] = append(byService[c.Service], c.ID)
		}
	}
	// dependents[s] : services en marche qui dépendent de s.
	dependents := map[string]int{}
	deps := map[string][]string{}
	for _, c := range all {
		if _, running := byService[c.Service]; !running || deps[c.Service] != nil {
			continue
		}
		deps[c.Service] = []string{}
		for _, d := range c.DependsOn {
			if _, running := byService[d]; running && d != c.Service && !slices.Contains(deps[c.Service], d) {
				deps[c.Service] = append(deps[c.Service], d)
				dependents[d]++
			}
		}
	}
	// Kahn : d'abord les services dont rien ne dépend.
	var ready, order []string
	for s := range byService {
		if dependents[s] == 0 {
			ready = append(ready, s)
		}
	}
	for len(ready) > 0 {
		slices.Sort(ready)
		s := ready[0]
		ready = ready[1:]
		ids := slices.Clone(byService[s])
		slices.Sort(ids)
		order = append(order, ids...)
		delete(byService, s)
		for _, d := range deps[s] {
			if dependents[d]--; dependents[d] == 0 {
				ready = append(ready, d)
			}
		}
	}
	// Une boucle de dépendances, que Compose refuse : le reste par nom.
	rest := make([]string, 0, len(byService))
	for s := range byService {
		rest = append(rest, s)
	}
	slices.SortFunc(rest, cmp.Compare)
	for _, s := range rest {
		ids := slices.Clone(byService[s])
		slices.Sort(ids)
		order = append(order, ids...)
	}
	return order
}

// Recover libère les applications notées figées par un ForgeNet interrompu,
// les bases d'abord. Une note n'est effacée que si tous ses conteneurs sont
// libres.
func (f *Freezer) Recover(ctx context.Context) error {
	pauses, err := f.settings.ListAppPauses(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range pauses {
		// La liste a pu vieillir : l'application est réservée le temps de la
		// libérer, pour qu'une nouvelle pause ne soit ni défaite ni effacée.
		f.mu.Lock()
		_, mine := f.active[p.ProjectID]
		if mine || f.recovering[p.ProjectID] {
			f.mu.Unlock()
			continue
		}
		f.recovering[p.ProjectID] = true
		f.mu.Unlock()
		err := f.recoverOne(ctx, p)
		f.mu.Lock()
		delete(f.recovering, p.ProjectID)
		f.mu.Unlock()
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// recoverOne libère une application notée figée, puis efface sa note.
func (f *Freezer) recoverOne(ctx context.Context, p *store.AppPause) error {
	if err := f.unpauseAll(ctx, p.Containers); err != nil {
		return fmt.Errorf("reprise de %s : %w", p.ProjectID, err)
	}
	if err := f.settings.DeleteAppPause(ctx, p.ProjectID); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	f.logger.Warn().Str("project_id", p.ProjectID).Time("figee_le", p.PausedAt).
		Msg("application restée figée par un arrêt de ForgeNet : libérée")
	return nil
}

// unpauseAll libère les conteneurs dans l'ordre inverse de la pause.
func (f *Freezer) unpauseAll(ctx context.Context, ids []string) error {
	var errs []error
	for _, id := range slices.Backward(ids) {
		if err := f.containers.Unpause(ctx, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Start libère les applications restées figées, et recommence tant que Docker
// ou la base ne répondent pas.
func (f *Freezer) Start() error {
	close(f.started)
	defer close(f.done)
	f.recoverUntilDone(false)
	return nil
}

// recoverUntilDone appelle Recover jusqu'à ce qu'il ne reste plus rien à
// libérer, ou jusqu'à l'arrêt. waitFirst attend un délai avant le premier essai.
func (f *Freezer) recoverUntilDone(waitFirst bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-f.stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	for first := true; ; first = false {
		if !first || waitFirst {
			select {
			case <-ctx.Done():
				return
			case <-time.After(f.retry):
			}
		}
		err := f.Recover(ctx)
		if err == nil || ctx.Err() != nil {
			return
		}
		f.logger.Warn().Err(err).Dur("nouvel_essai", f.retry).Msg("libération des applications restées figées incomplète")
	}
}

// retryRecovery relance la libération en arrière-plan après une reprise
// ratée, pour que l'application n'attende pas le prochain démarrage de
// ForgeNet. Une seule relance tourne à la fois.
func (f *Freezer) retryRecovery() {
	f.mu.Lock()
	defer f.mu.Unlock()
	select {
	case <-f.stop:
		return // l'arrêt laisse la note au prochain démarrage
	default:
	}
	if f.retrying {
		return
	}
	f.retrying = true
	f.background.Go(func() {
		f.recoverUntilDone(true)
		f.mu.Lock()
		f.retrying = false
		f.mu.Unlock()
	})
}

// Shutdown libère toutes les applications figées par ce ForgeNet : un arrêt
// propre ne laisse rien de figé. Il rend la main à l'échéance de ctx même si
// Docker ne répond plus ; les reprises continuent alors en arrière-plan, et
// une note restée sera reprise au prochain démarrage.
func (f *Freezer) Shutdown(ctx context.Context) error {
	f.stopOnce.Do(func() { close(f.stop) })
	f.mu.Lock()
	active := make([]*Freeze, 0, len(f.active))
	for _, fz := range f.active {
		active = append(active, fz)
	}
	f.mu.Unlock()

	var (
		mu   sync.Mutex
		errs []error
		wg   sync.WaitGroup
	)
	for _, fz := range active {
		wg.Go(func() {
			// Une pause déjà expirée n'est pas une erreur d'arrêt ; une
			// reprise ratée, si : fz.err est relu après la fin de la reprise.
			_ = fz.Resume(ctx)
			if fz.err != nil {
				mu.Lock()
				errs = append(errs, fz.err)
				mu.Unlock()
			}
		})
	}
	resumed := make(chan struct{})
	go func() {
		wg.Wait()
		f.background.Wait()
		close(resumed)
	}()
	select {
	case <-resumed:
	case <-ctx.Done():
		mu.Lock()
		defer mu.Unlock()
		return errors.Join(append(errs, ctx.Err())...)
	}
	select {
	case <-f.started:
	default:
		return errors.Join(errs...)
	}
	select {
	case <-f.done:
	case <-ctx.Done():
		errs = append(errs, ctx.Err())
	}
	return errors.Join(errs...)
}

// Freeze est une application figée.
type Freeze struct {
	freezer    *Freezer
	projectID  string
	containers []string
	limit      time.Duration
	timer      *time.Timer

	mu       sync.Mutex
	state    freezeState
	err      error
	expired  chan struct{}
	released chan struct{}
}

type freezeState int

const (
	frozen freezeState = iota
	resumed
	expiredState
)

// Expired est fermé quand la pause a atteint sa durée maximale et que
// l'application est repartie : la copie en cours doit être abandonnée.
func (fz *Freeze) Expired() <-chan struct{} { return fz.expired }

// Limit est la durée maximale de cette pause.
func (fz *Freeze) Limit() time.Duration { return fz.limit }

// Resume libère l'application, les bases d'abord, et efface la note. Elle
// aboutit même si ctx est annulé. Après l'échéance, l'application est déjà
// repartie : Resume renvoie ErrPauseExpired. Un second appel ne fait rien.
func (fz *Freeze) Resume(ctx context.Context) error {
	fz.mu.Lock()
	switch fz.state {
	case expiredState:
		fz.mu.Unlock()
		<-fz.released
		return errors.Join(ErrPauseExpired, fz.err)
	case resumed:
		fz.mu.Unlock()
		<-fz.released
		return fz.err
	}
	fz.state = resumed
	fz.timer.Stop()
	fz.mu.Unlock()
	fz.err = fz.release(ctx)
	close(fz.released)
	return fz.err
}

// expire est appelé à l'échéance de la pause.
func (fz *Freeze) expire() {
	fz.mu.Lock()
	if fz.state != frozen {
		fz.mu.Unlock()
		return
	}
	fz.state = expiredState
	fz.mu.Unlock()
	fz.freezer.logger.Warn().Str("project_id", fz.projectID).Dur("limite", fz.limit).
		Msg("pause trop longue : l'application repart, la copie est abandonnée")
	fz.err = fz.release(context.Background())
	close(fz.expired)
	close(fz.released)
}

// release libère les conteneurs, en réessayant, puis efface la note. Si la
// reprise échoue malgré tout, la note reste : le prochain démarrage de ForgeNet
// libérera l'application.
func (fz *Freeze) release(ctx context.Context) error {
	f := fz.freezer
	// L'application ne quitte la liste des pauses actives qu'une fois sa note
	// effacée : Recover ne peut pas la voir entre les deux. Si la reprise a
	// échoué, la libération est relancée en arrière-plan.
	var failed bool
	defer func() {
		f.mu.Lock()
		delete(f.active, fz.projectID)
		f.mu.Unlock()
		if failed {
			f.retryRecovery()
		}
	}()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseTimeout)
	defer cancel()
	var err error
	for attempt := range releaseAttempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(f.backoff):
			}
		}
		if err = f.unpauseAll(ctx, fz.containers); err == nil {
			break
		}
	}
	if err != nil {
		failed = true
		f.logger.Error().Err(err).Str("project_id", fz.projectID).Dur("nouvel_essai", f.retry).Msg("reprise de l'application impossible : nouvel essai en arrière-plan")
		return fmt.Errorf("reprise de %s : %w", fz.projectID, err)
	}
	if err := f.settings.DeleteAppPause(ctx, fz.projectID); err != nil && !errors.Is(err, store.ErrNotFound) {
		// Les conteneurs sont libres, mais la note restée bloquerait les
		// pauses suivantes : la relance l'effacera.
		failed = true
		return err
	}
	return nil
}

package backup_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/backup"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
)

// fakeContainers simule les conteneurs d'une stack et note chaque geste.
type fakeContainers struct {
	mu      sync.Mutex
	stack   []orchestrator.StackContainer
	paused  map[string]bool
	actions []string
	// pauseErr fait échouer la pause de ce conteneur.
	pauseErr map[string]error
	// pauseLate fige ce conteneur mais renvoie quand même une erreur, comme
	// une requête expirée alors que le démon a fait le travail.
	pauseLate map[string]error
	// unpauseErrs fait échouer autant de reprises.
	unpauseErrs int
	// onPause est appelé avant chaque pause.
	onPause func(id string)
	// onUnpause est appelé avant chaque reprise.
	onUnpause func(id string)
}

func (f *fakeContainers) StackContainers(_ context.Context, project string) ([]orchestrator.StackContainer, error) {
	if project != "forgenet-boutique" {
		return nil, nil
	}
	return f.stack, nil
}

func (f *fakeContainers) Pause(_ context.Context, id string) error {
	if f.onPause != nil {
		f.onPause(id)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.pauseErr[id]; err != nil {
		return err
	}
	if err := f.pauseLate[id]; err != nil {
		f.paused[id] = true
		return err
	}
	f.actions = append(f.actions, "pause "+id)
	f.paused[id] = true
	return nil
}

func (f *fakeContainers) Unpause(_ context.Context, id string) error {
	f.mu.Lock()
	hook := f.onUnpause
	f.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.unpauseErrs > 0 {
		f.unpauseErrs--
		return errors.New("démon injoignable")
	}
	if f.paused[id] {
		f.actions = append(f.actions, "reprise "+id)
	}
	delete(f.paused, id)
	return nil
}

func (f *fakeContainers) state() ([]string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.actions...), len(f.paused)
}

// boutique : web dépend de app, qui dépend de db et de cache ; worker est
// arrêté et n'est donc pas figé.
func boutique() *fakeContainers {
	return &fakeContainers{
		paused: map[string]bool{},
		stack: []orchestrator.StackContainer{
			{ID: "c-db", Service: "db", State: orchestrator.StateRunning},
			{ID: "c-web", Service: "web", DependsOn: []string{"app"}, State: orchestrator.StateRunning},
			{ID: "c-cache", Service: "cache", State: orchestrator.StateRunning},
			{ID: "c-app", Service: "app", DependsOn: []string{"db", "cache"}, State: orchestrator.StateRunning},
			{ID: "c-worker", Service: "worker", DependsOn: []string{"db"}, State: orchestrator.StateExited},
		},
	}
}

func newBackupStore(t *testing.T) store.BackupStore {
	t.Helper()
	st, err := sqlite.Open(context.Background(), config.DatabaseConfig{
		Path: ":memory:", BusyTimeout: 2 * time.Second, MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })
	return st.Backups()
}

func newFreezer(c backup.Containers, s store.BackupStore, opts ...backup.FreezerOption) *backup.Freezer {
	opts = append([]backup.FreezerOption{backup.WithRetryDelays(time.Millisecond, 10*time.Millisecond)}, opts...)
	return backup.NewFreezer(c, s, zerolog.Nop(), opts...)
}

func pauses(t *testing.T, s store.BackupStore) []*store.AppPause {
	t.Helper()
	got, err := s.ListAppPauses(context.Background())
	require.NoError(t, err)
	return got
}

func TestFreeze_OrdreEtReprise(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	fz, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)

	actions, n := c.state()
	assert.Equal(t, []string{"pause c-web", "pause c-app", "pause c-cache", "pause c-db"}, actions,
		"un service est figé avant ceux dont il dépend")
	assert.Equal(t, 4, n, "le service arrêté n'est pas figé")

	require.NoError(t, fz.Resume(ctx))
	actions, n = c.state()
	assert.Equal(t, []string{"reprise c-db", "reprise c-cache", "reprise c-app", "reprise c-web"}, actions[4:],
		"les bases repartent d'abord")
	assert.Zero(t, n)
	assert.Empty(t, pauses(t, s), "la note est effacée")
	require.NoError(t, fz.Resume(ctx), "un second appel ne fait rien")
	select {
	case <-fz.Expired():
		t.Fatal("la pause n'a pas expiré")
	default:
	}
}

func TestFreeze_NoteEcriteAvantDeFiger(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	var seen []*store.AppPause
	c.onPause = func(string) {
		if seen == nil {
			seen = pauses(t, s)
		}
	}
	fz, err := newFreezer(c, s, backup.WithClock(func() time.Time { return at })).Freeze(ctx, "boutique")
	require.NoError(t, err)
	defer func() { _ = fz.Resume(ctx) }()

	require.Len(t, seen, 1, "la note existe avant la première pause")
	assert.Equal(t, "boutique", seen[0].ProjectID)
	assert.Equal(t, []string{"c-web", "c-app", "c-cache", "c-db"}, seen[0].Containers)
	assert.True(t, at.Equal(seen[0].PausedAt))
	assert.True(t, at.Add(backup.DefaultPauseLimit).Equal(seen[0].Deadline), "60 secondes par défaut")
	assert.Equal(t, backup.DefaultPauseLimit, fz.Limit())
}

func TestFreeze_DureeReglableParApplication(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	require.NoError(t, s.SaveBackupSettings(ctx, &store.BackupSettings{ProjectID: "boutique", PauseLimit: 90 * time.Second, UpdatedBy: "user:usr_1"}))
	fz, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)
	defer func() { _ = fz.Resume(ctx) }()
	assert.Equal(t, 90*time.Second, fz.Limit())
	p := pauses(t, s)
	require.Len(t, p, 1)
	assert.Equal(t, 90*time.Second, p[0].Deadline.Sub(p[0].PausedAt))
}

func TestFreeze_EcheanceRelanceLApplication(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	fz, err := newFreezer(c, s, backup.WithDefaultPauseLimit(50*time.Millisecond)).Freeze(ctx, "boutique")
	require.NoError(t, err)

	select {
	case <-fz.Expired():
	case <-time.After(5 * time.Second):
		t.Fatal("la pause n'a pas expiré")
	}
	_, n := c.state()
	assert.Zero(t, n, "l'application est repartie seule")
	assert.Empty(t, pauses(t, s))
	require.ErrorIs(t, fz.Resume(ctx), backup.ErrPauseExpired, "la copie doit être abandonnée")
}

func TestFreeze_EchecDePauseDefaitTout(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	c.pauseErr = map[string]error{"c-cache": errors.New("refus du démon")}
	f := newFreezer(c, s)
	_, err := f.Freeze(ctx, "boutique")
	require.Error(t, err)

	actions, n := c.state()
	assert.Equal(t, []string{"pause c-web", "pause c-app", "reprise c-app", "reprise c-web"}, actions)
	assert.Zero(t, n)
	assert.Empty(t, pauses(t, s))

	c.pauseErr = nil
	fz, err := f.Freeze(ctx, "boutique")
	require.NoError(t, err, "un échec ne bloque pas la pause suivante")
	require.NoError(t, fz.Resume(ctx))
}

func TestFreeze_Refus(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	f := newFreezer(c, s)

	_, err := f.Freeze(ctx, "Pas valide")
	require.ErrorIs(t, err, orchestrator.ErrInvalidArgument)
	_, err = f.Freeze(ctx, "vide")
	require.ErrorIs(t, err, backup.ErrNothingToFreeze)

	fz, err := f.Freeze(ctx, "boutique")
	require.NoError(t, err)
	_, err = f.Freeze(ctx, "boutique")
	require.ErrorIs(t, err, backup.ErrAlreadyFrozen)
	// Un autre ForgeNet sur la même base (ou une note restée) : refusé aussi.
	_, err = newFreezer(c, s).Freeze(ctx, "boutique")
	require.ErrorIs(t, err, backup.ErrAlreadyFrozen)
	require.NoError(t, fz.Resume(ctx))
	assert.Empty(t, pauses(t, s))
}

func TestFreeze_RepriseReessayee(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	fz, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)
	c.mu.Lock()
	c.unpauseErrs = 2 // deux essais ratés, le troisième passe
	c.mu.Unlock()
	require.NoError(t, fz.Resume(ctx))
	_, n := c.state()
	assert.Zero(t, n)
	assert.Empty(t, pauses(t, s))
}

func TestFreeze_RepriseImpossibleGardeLaNote(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	fz, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)
	c.mu.Lock()
	c.unpauseErrs = 1000
	c.mu.Unlock()
	require.Error(t, fz.Resume(ctx))
	require.Len(t, pauses(t, s), 1, "la note reste pour le prochain démarrage")

	c.mu.Lock()
	c.unpauseErrs = 0
	c.mu.Unlock()
	require.NoError(t, newFreezer(c, s).Recover(ctx))
	_, n := c.state()
	assert.Zero(t, n)
	assert.Empty(t, pauses(t, s))
}

func TestRecover_LibereCeQuiEtaitFige(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	// Un premier ForgeNet fige l'application puis s'arrête net, sans reprise.
	_, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)
	_, n := c.state()
	require.Equal(t, 4, n)

	// Le suivant démarre.
	f := newFreezer(c, s)
	go func() { _ = f.Start() }()
	require.Eventually(t, func() bool { _, n := c.state(); return n == 0 }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(pauses(t, s)) == 0 }, 5*time.Second, 10*time.Millisecond)
	actions, _ := c.state()
	assert.Equal(t, []string{"reprise c-db", "reprise c-cache", "reprise c-app", "reprise c-web"}, actions[4:])
	require.NoError(t, f.Shutdown(ctx))
}

func TestStart_RecommenceTantQueDockerNeRepondPas(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	_, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.NoError(t, err)
	c.mu.Lock()
	c.unpauseErrs = 20 // plusieurs tours de Recover
	c.mu.Unlock()

	f := newFreezer(c, s)
	go func() { _ = f.Start() }()
	require.Eventually(t, func() bool { return len(pauses(t, s)) == 0 }, 5*time.Second, 10*time.Millisecond)
	require.NoError(t, f.Shutdown(ctx))
}

func TestShutdown_LibereLesApplicationsFigees(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	f := newFreezer(c, s)
	go func() { _ = f.Start() }()
	fz, err := f.Freeze(ctx, "boutique")
	require.NoError(t, err)

	require.NoError(t, f.Shutdown(ctx))
	_, n := c.state()
	assert.Zero(t, n, "un arrêt propre ne laisse rien de figé")
	assert.Empty(t, pauses(t, s))
	require.NoError(t, fz.Resume(ctx))
}

func TestShutdown_SansStart(t *testing.T) {
	require.NoError(t, newFreezer(boutique(), newBackupStore(t)).Shutdown(context.Background()))
}

// slowStore retient l'écriture de la note, ou renvoie une liste de notes
// périmée, pour placer un arrêt ou une libération au pire moment.
type slowStore struct {
	store.BackupStore
	createEntered chan struct{}
	createProceed chan struct{}
	staleList     []*store.AppPause
}

func (s *slowStore) CreateAppPause(ctx context.Context, p *store.AppPause) error {
	if s.createEntered != nil {
		close(s.createEntered)
		<-s.createProceed
	}
	return s.BackupStore.CreateAppPause(ctx, p)
}

func (s *slowStore) ListAppPauses(ctx context.Context) ([]*store.AppPause, error) {
	if s.staleList != nil {
		return s.staleList, nil
	}
	return s.BackupStore.ListAppPauses(ctx)
}

// Un arrêt qui tombe pendant l'écriture de la note ne doit ni planter, ni
// laisser l'application figée.
func TestShutdown_PendantUneMiseEnPause(t *testing.T) {
	ctx := context.Background()
	c := boutique()
	s := &slowStore{BackupStore: newBackupStore(t), createEntered: make(chan struct{}), createProceed: make(chan struct{})}
	f := newFreezer(c, s)

	frozen := make(chan error, 1)
	go func() {
		_, err := f.Freeze(ctx, "boutique")
		frozen <- err
	}()
	<-s.createEntered
	stopped := make(chan error, 1)
	go func() { stopped <- f.Shutdown(ctx) }()
	time.Sleep(50 * time.Millisecond) // Shutdown atteint la pause en cours
	close(s.createProceed)

	require.NoError(t, <-stopped)
	<-frozen
	_, n := c.state()
	assert.Zero(t, n, "rien ne reste figé après l'arrêt")
	assert.Empty(t, pauses(t, s))
}

func TestFreeze_RefuseApresShutdown(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	f := newFreezer(c, s)
	require.NoError(t, f.Shutdown(ctx))
	_, err := f.Freeze(ctx, "boutique")
	require.ErrorIs(t, err, backup.ErrStopped)
	_, n := c.state()
	assert.Zero(t, n)
}

// Une pause expirée dont la reprise échoue reste une erreur pour l'arrêt :
// des conteneurs sont encore figés.
func TestShutdown_SignaleUneRepriseRateeApresEcheance(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	f := newFreezer(c, s, backup.WithDefaultPauseLimit(30*time.Millisecond))
	unpausing, proceed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	c.mu.Lock()
	c.unpauseErrs = 1000
	c.onUnpause = func(string) {
		once.Do(func() { close(unpausing) })
		<-proceed
	}
	c.mu.Unlock()
	_, err := f.Freeze(ctx, "boutique")
	require.NoError(t, err)

	<-unpausing // l'échéance est tombée, sa reprise est en cours
	stopped := make(chan error, 1)
	go func() { stopped <- f.Shutdown(ctx) }()
	time.Sleep(50 * time.Millisecond)
	close(proceed)
	require.Error(t, <-stopped)
	require.Len(t, pauses(t, s), 1, "la note reste pour le prochain démarrage")
}

// Si Docker ne répond plus pendant une pause, l'arrêt rend la main à son
// échéance au lieu d'attendre sans fin.
func TestShutdown_RespecteSonDelai(t *testing.T) {
	c, s := boutique(), newBackupStore(t)
	blocked, unblock := make(chan struct{}), make(chan struct{})
	var once sync.Once
	c.onPause = func(string) {
		once.Do(func() { close(blocked) })
		<-unblock
	}
	t.Cleanup(func() { close(unblock) })
	f := newFreezer(c, s)
	go func() { _, _ = f.Freeze(context.Background(), "boutique") }()
	<-blocked

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- f.Shutdown(ctx) }()
	select {
	case err := <-stopped:
		require.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(3 * time.Second):
		t.Fatal("Shutdown ne respecte pas son délai")
	}
}

// Recover travaille sur une liste lue avant : il ne doit pas libérer une
// application qu'une nouvelle pause est en train de figer.
func TestRecover_NeTouchePasUneNouvellePause(t *testing.T) {
	ctx := context.Background()
	c := boutique()
	base := newBackupStore(t)
	// La note de l'ancienne pause a déjà été effacée, mais Recover l'a lue avant.
	s := &slowStore{BackupStore: base, staleList: []*store.AppPause{{
		ProjectID: "boutique", Containers: []string{"c-web", "c-app", "c-cache", "c-db"},
		PausedAt: time.Now().UTC(), Deadline: time.Now().UTC().Add(time.Minute),
	}}}
	recovering, proceed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	c.onUnpause = func(string) {
		once.Do(func() { close(recovering) })
		<-proceed
	}
	f := newFreezer(c, s)
	recovered := make(chan error, 1)
	go func() { recovered <- f.Recover(ctx) }()
	<-recovering

	_, err := f.Freeze(ctx, "boutique")
	close(proceed)
	require.NoError(t, <-recovered)
	require.ErrorIs(t, err, backup.ErrAlreadyFrozen, "une libération en cours bloque la nouvelle pause")
}

// Un conteneur figé par le démon alors que sa requête a expiré repart aussi.
func TestFreeze_EchecTardifLibereTout(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	c.pauseLate = map[string]error{"c-cache": context.DeadlineExceeded}
	_, err := newFreezer(c, s).Freeze(ctx, "boutique")
	require.Error(t, err)
	_, n := c.state()
	assert.Zero(t, n, "même le conteneur figé en retard repart")
	assert.Empty(t, pauses(t, s))
}

// Une reprise ratée pendant que ForgeNet tourne est relancée en arrière-plan :
// l'application n'attend pas le prochain démarrage pour repartir.
func TestFreeze_RepriseRateeRelanceeEnArrierePlan(t *testing.T) {
	ctx := context.Background()
	c, s := boutique(), newBackupStore(t)
	f := newFreezer(c, s)
	fz, err := f.Freeze(ctx, "boutique")
	require.NoError(t, err)
	c.mu.Lock()
	c.unpauseErrs = 12 // trois essais de quatre conteneurs : la reprise échoue
	c.mu.Unlock()
	require.Error(t, fz.Resume(ctx))

	require.Eventually(t, func() bool { _, n := c.state(); return n == 0 }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(pauses(t, s)) == 0 }, 5*time.Second, 10*time.Millisecond)
	fz, err = f.Freeze(ctx, "boutique")
	require.NoError(t, err, "la sauvegarde suivante peut figer l'application")
	require.NoError(t, fz.Resume(ctx))
	require.NoError(t, f.Shutdown(ctx))
}

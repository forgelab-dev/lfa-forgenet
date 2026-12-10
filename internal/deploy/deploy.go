// Package deploy enregistre les déploiements, les exécute dans l'ordre de leur
// création et les fait avancer dans leur machine à états (ADR-0004).
//
// Une stack Compose par projet, nommée « forgenet-<projet> ». Un seul
// déploiement s'exécute à la fois : deux mises à jour d'une même stack ne se
// croisent jamais, et la file reste dans la base, ce qui survit à un redémarrage.
package deploy

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/sealed"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

var (
	// ErrInvalid indique une demande incomplète ou un fichier refusé.
	ErrInvalid = errors.New("demande de déploiement invalide")
	// ErrUnsupported indique une source que ForgeNet ne sait pas encore déployer.
	ErrUnsupported = errors.New("source de déploiement pas encore prise en charge")
	// ErrNotCancellable indique un déploiement qui ne peut plus être annulé.
	ErrNotCancellable = errors.New("déploiement non annulable dans son état actuel")
	// ErrBusy indique qu'un déploiement du projet est en attente ou en cours.
	ErrBusy = errors.New("un déploiement du projet est en attente ou en cours")
)

// Stacks est la part du moteur Compose dont le service a besoin.
type Stacks interface {
	// vars (« NOM=valeur ») sont les valeurs d'une installation (ADR-0019).
	Validate(ctx context.Context, content []byte, vars []string) error
	Deploy(ctx context.Context, project string, content []byte, vars []string, out compose.OutputFunc) error
	Remove(ctx context.Context, project string, removeVolumes bool) error
	Services(ctx context.Context, project string) ([]compose.Service, error)
	Projects(ctx context.Context) ([]compose.Project, error)
}

const (
	// MaxComposeSize borne la taille d'un fichier Compose reçu.
	MaxComposeSize = 1 << 20
	// stackPrefix distingue les stacks de ForgeNet des projets Compose de l'hôte.
	stackPrefix = "forgenet-"

	defaultTimeout      = 15 * time.Minute
	defaultPollInterval = 5 * time.Second
	// batchSize borne le nombre de déploiements lus à chaque passage de la file.
	batchSize = 20
	// writeTimeout borne l'écriture d'un état, faite même après une annulation.
	writeTimeout = 10 * time.Second
	// cancelWait borne l'attente de l'arrêt d'un déploiement annulé.
	cancelWait = 30 * time.Second

	interruptedMessage = "interrompu par l'arrêt du serveur"
)

// projectIDPattern garde des noms de stack valides pour Compose une fois préfixés.
var projectIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// StackName renvoie le nom du projet Compose d'un projet ForgeNet.
func StackName(projectID string) string {
	return stackPrefix + projectID
}

// Networks branche les services tcp d'une installation sur le réseau interne
// de sa base (ADR-0018) ; *servicenet.Service en est l'implémentation.
type Networks interface {
	// Attach renvoie une ligne par service branché, pour le journal.
	Attach(ctx context.Context, projectID string, services []store.TCPService) ([]string, error)
	// Remove retire le réseau du projet ; un réseau absent n'est pas une erreur.
	Remove(ctx context.Context, projectID string) error
}

// CreateRequest décrit un déploiement à créer.
type CreateRequest struct {
	ProjectID   string
	SourceType  store.DeploymentSourceType
	Content     string // fichier Compose
	TargetEnv   string
	RequestID   string // clé d'idempotence, facultative
	TriggeredBy string // ex: "user:usr_…"

	// Template et Variables décrivent une installation du Marketplace
	// (ADR-0019). Sans Variables, celles du déploiement précédent du projet
	// sont reprises : un fichier redéployé à la main garde ainsi ses mots de
	// passe.
	Template  string
	Variables []Variable
	// TCPServices sont les services du template qui déclarent un port tcp
	// (ADR-0018). Vides, ceux du déploiement précédent sont repris : un
	// redéploiement à la main garde la base joignable.
	TCPServices []store.TCPService
	// NewProject refuse un projet qui a déjà un déploiement ou une stack
	// (ErrExists) : une installation ne remplace jamais une application.
	NewProject bool
}

// Service enregistre et exécute les déploiements. Start et Shutdown en font un
// serveur comme les autres pour le binaire.
type Service struct {
	store   store.DeploymentStore
	stacks  Stacks
	box     *sealed.Box // chiffre les valeurs des installations ; nil sans clé
	auditor audit.Auditor
	logger  zerolog.Logger
	timeout time.Duration
	poll    time.Duration
	// afterDeploy est appelée après chaque déploiement réussi d'un projet.
	afterDeploy func(ctx context.Context, projectID string)
	// networks branche les services tcp des installations ; nil, rien n'est branché.
	networks Networks

	wake chan struct{}
	// events diffuse les changements d'état et le journal aux flux (Watch, Logs).
	events *broker

	mu      sync.Mutex
	busy    map[string]bool       // projets en cours de déploiement ou de suppression
	running map[string]*execution // déploiements en cours, par identifiant

	// stop arrête la prise de nouveaux déploiements ; kill interrompt celui en
	// cours, une fois le délai de grâce écoulé. Shutdown les ferme.
	stop     chan struct{}
	kill     chan struct{}
	stopOnce sync.Once
	killOnce sync.Once
	started  chan struct{}
	done     chan struct{}
}

type execution struct {
	cancel context.CancelFunc
	reason string // motif d'annulation, vide si personne n'a annulé
	// done est fermé quand l'exécution est finie et le projet libéré.
	done chan struct{}
}

// Option règle le service.
type Option func(*Service)

// WithTimeout borne la durée d'un déploiement.
func WithTimeout(d time.Duration) Option { return func(s *Service) { s.timeout = d } }

// WithPollInterval règle la relecture de la file quand rien ne la réveille.
func WithPollInterval(d time.Duration) Option { return func(s *Service) { s.poll = d } }

// WithAfterDeploy appelle f après chaque déploiement réussi, avec le projet :
// par exemple pour rebrancher ses domaines sur des conteneurs recréés
// (ADR-0008). f ne fait pas échouer le déploiement, déjà terminé.
func WithAfterDeploy(f func(ctx context.Context, projectID string)) Option {
	return func(s *Service) { s.afterDeploy = f }
}

// WithNetworks branche les services tcp de chaque installation sur le réseau
// interne de sa base, comme dernière étape du déploiement (ADR-0018), et
// retire ce réseau avec la stack.
func WithNetworks(n Networks) Option { return func(s *Service) { s.networks = n } }

// New crée le service ; Start lance l'exécution de la file.
func New(st store.DeploymentStore, stacks Stacks, auditor audit.Auditor, logger zerolog.Logger, opts ...Option) *Service {
	s := &Service{
		store:   st,
		stacks:  stacks,
		auditor: auditor,
		logger:  logger.With().Str("component", "deploy").Logger(),
		timeout: defaultTimeout,
		poll:    defaultPollInterval,
		wake:    make(chan struct{}, 1),
		events:  newBroker(),
		busy:    make(map[string]bool),
		running: make(map[string]*execution),
		stop:    make(chan struct{}),
		kill:    make(chan struct{}),
		started: make(chan struct{}),
		done:    make(chan struct{}),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Create vérifie et enregistre un déploiement, en attente, puis réveille la
// file. Avec une clé d'idempotence déjà vue, il renvoie le déploiement existant.
func (s *Service) Create(ctx context.Context, req CreateRequest) (*store.Deployment, error) {
	d, _, err := s.CreateOnce(ctx, req)
	return d, err
}

// CreateOnce fait comme Create, et dit si le déploiement vient d'être créé :
// faux quand la clé d'idempotence a rendu un déploiement existant. Une
// installation ne renvoie ses secrets générés que la première fois.
func (s *Service) CreateOnce(ctx context.Context, req CreateRequest) (*store.Deployment, bool, error) {
	d, created, err := s.create(ctx, req)
	meta := map[string]any{"success": err == nil, "project_id": req.ProjectID, "source": string(req.SourceType)}
	if req.Template != "" {
		meta["template"] = req.Template
	}
	if len(req.Variables) > 0 {
		meta["variables"] = variableNames(req.Variables)
	}
	resource := "project:" + req.ProjectID
	if err != nil {
		meta["error"] = redactor(req.Variables)(err.Error())
	} else {
		resource = "deployment:" + d.ID
	}
	s.audit(ctx, "deployment.create", resource, meta)
	return d, created, err
}

func (s *Service) create(ctx context.Context, req CreateRequest) (*store.Deployment, bool, error) {
	d, existing, err := s.prepare(ctx, req)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		return existing, false, nil
	}
	if err := s.store.CreateDeployment(ctx, d); err != nil {
		// Deux appels avec la même clé en même temps : le second rend le premier.
		if errors.Is(err, store.ErrConflict) && req.RequestID != "" {
			existing, err := s.byRequestID(ctx, req)
			return existing, false, err
		}
		return nil, false, err
	}
	s.notify()
	return d, true, nil
}

// prepare vérifie req et construit le déploiement à enregistrer, ou rend
// celui que la clé d'idempotence a déjà créé (existing).
func (s *Service) prepare(ctx context.Context, req CreateRequest) (d, existing *store.Deployment, err error) {
	if err := validateProjectID(req.ProjectID); err != nil {
		return nil, nil, err
	}
	if req.SourceType != store.SourceCompose {
		return nil, nil, fmt.Errorf("%w : %s", ErrUnsupported, req.SourceType)
	}
	if strings.TrimSpace(req.Content) == "" {
		return nil, nil, fmt.Errorf("%w : fichier Compose vide", ErrInvalid)
	}
	if len(req.Content) > MaxComposeSize {
		return nil, nil, fmt.Errorf("%w : fichier Compose de plus de %d octets", ErrInvalid, MaxComposeSize)
	}

	if found, err := s.byRequestID(ctx, req); found != nil || err != nil {
		return nil, found, err
	}

	// Le déploiement précédent du projet trace la chaîne des versions.
	previous, err := s.store.ListDeployments(ctx, req.ProjectID, 1, 0)
	if err != nil {
		return nil, nil, err
	}
	if req.NewProject {
		if err := s.checkNewProject(ctx, req.ProjectID, len(previous) > 0); err != nil {
			return nil, nil, err
		}
	}

	template, vars, sealedVars := req.Template, req.Variables, []byte(nil)
	tcpServices := req.TCPServices
	if len(tcpServices) == 0 && len(previous) > 0 {
		tcpServices = previous[0].TCPServices
	}
	switch {
	case len(vars) > 0:
		if sealedVars, err = s.sealVariables(vars); err != nil {
			return nil, nil, err
		}
	case len(previous) > 0 && previous[0].VariablesSealed != nil:
		// Le chiffré est repris tel quel ; il n'est ouvert que pour vérifier
		// le fichier avec ses valeurs.
		if vars, err = s.openVariables(previous[0]); err != nil {
			return nil, nil, err
		}
		sealedVars = previous[0].VariablesSealed
		if template == "" {
			template = previous[0].Template
		}
	}

	if err := s.stacks.Validate(ctx, []byte(req.Content), environment(vars)); err != nil {
		if errors.Is(err, compose.ErrInvalidFile) {
			// Compose peut citer une valeur dans son refus.
			return nil, nil, fmt.Errorf("%w : %s", ErrInvalid, redactor(vars)(err.Error()))
		}
		return nil, nil, err
	}

	d = &store.Deployment{
		ID:              ids.New("dep"),
		ProjectID:       req.ProjectID,
		SourceType:      req.SourceType,
		SourceContent:   req.Content,
		State:           store.DeploymentPending,
		TargetEnv:       req.TargetEnv,
		TriggeredBy:     req.TriggeredBy,
		RequestID:       req.RequestID,
		Template:        template,
		VariablesSealed: sealedVars,
		TCPServices:     tcpServices,
	}
	if len(previous) > 0 {
		d.PreviousDeploymentID = previous[0].ID
	}
	return d, nil, nil
}

// checkNewProject refuse un projet déjà connu : par un déploiement, ou par une
// stack en place sur l'hôte, laissée par une base effacée.
func (s *Service) checkNewProject(ctx context.Context, projectID string, deployed bool) error {
	if deployed {
		return fmt.Errorf("%w : %s", ErrExists, projectID)
	}
	stacks, err := s.ListStacks(ctx)
	if err != nil {
		return err
	}
	for _, st := range stacks {
		if st.ProjectID == projectID {
			return fmt.Errorf("%w : %s (stack en place)", ErrExists, projectID)
		}
	}
	return nil
}

// byRequestID renvoie le déploiement déjà créé avec la clé de req, ou nil.
func (s *Service) byRequestID(ctx context.Context, req CreateRequest) (*store.Deployment, error) {
	if req.RequestID == "" {
		return nil, nil
	}
	existing, err := s.store.GetDeploymentByRequestID(ctx, req.RequestID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if existing.ProjectID != req.ProjectID {
		return nil, fmt.Errorf("%w : clé d'idempotence déjà utilisée pour un autre projet", ErrInvalid)
	}
	return existing, nil
}

// Get renvoie un déploiement.
func (s *Service) Get(ctx context.Context, id string) (*store.Deployment, error) {
	return s.store.GetDeployment(ctx, id)
}

// List liste les déploiements d'un projet (tous si projectID est vide), du plus récent au plus ancien.
func (s *Service) List(ctx context.Context, projectID string, limit, offset int) ([]*store.Deployment, error) {
	return s.store.ListDeployments(ctx, projectID, limit, offset)
}

// Cancel annule un déploiement en attente, ou interrompt un déploiement en
// construction ou en cours de déploiement, et attend qu'il soit arrêté.
// Interrompre `docker compose up` peut laisser la stack à moitié mise à jour :
// un nouveau déploiement la remet d'aplomb.
func (s *Service) Cancel(ctx context.Context, id, reason string) (*store.Deployment, error) {
	d, err := s.cancel(ctx, id, reason)
	meta := map[string]any{"success": err == nil, "reason": reason}
	if err != nil {
		meta["error"] = err.Error()
	}
	s.audit(ctx, "deployment.cancel", "deployment:"+id, meta)
	return d, err
}

func (s *Service) cancel(ctx context.Context, id, reason string) (*store.Deployment, error) {
	message := "annulé"
	if reason = strings.TrimSpace(reason); reason != "" {
		message += " : " + reason
	}

	// Trois essais : l'exécuteur peut prendre le déploiement entre la lecture
	// de son état et l'annulation.
	for range 3 {
		d, err := s.store.GetDeployment(ctx, id)
		if err != nil {
			return nil, err
		}
		switch d.State {
		case store.DeploymentPending:
			cancelled, err := s.store.TransitionDeployment(ctx, id, store.DeploymentPending, store.DeploymentCancelled, message)
			if errors.Is(err, store.ErrConflict) {
				continue
			}
			if err == nil {
				s.events.publish(id, event{deployment: cancelled})
			}
			return cancelled, err
		case store.DeploymentBuilding, store.DeploymentDeploying:
			done, ok := s.interrupt(id, message)
			if !ok {
				continue
			}
			return s.waitFinished(ctx, id, done)
		default:
			return nil, fmt.Errorf("%w : %s", ErrNotCancellable, d.State)
		}
	}
	return nil, fmt.Errorf("%w : l'état change trop vite, réessayez", ErrNotCancellable)
}

// interrupt annule l'exécution en cours de id et renvoie le signal de sa fin ;
// false si elle n'est pas (ou plus) en cours.
func (s *Service) interrupt(id, reason string) (<-chan struct{}, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.running[id]
	if !ok {
		return nil, false
	}
	run.reason = reason
	run.cancel()
	return run.done, true
}

// waitFinished attend la fin d'un déploiement interrompu, projet libéré
// compris : l'état final est écrit un instant avant, et une suppression de la
// stack lancée entre les deux serait refusée comme « occupée ». L'attente est
// bornée ; le déploiement est relu tel qu'il est alors.
func (s *Service) waitFinished(ctx context.Context, id string, done <-chan struct{}) (*store.Deployment, error) {
	wait, cancel := context.WithTimeout(ctx, cancelWait)
	defer cancel()
	select {
	case <-done:
	case <-wait.Done():
	}
	return s.store.GetDeployment(ctx, id)
}

// DeleteStack supprime la stack en service d'un projet. Il est refusé tant
// qu'un déploiement du projet attend ou s'exécute : sans cela, ce déploiement
// recréerait la stack juste après sa suppression.
func (s *Service) DeleteStack(ctx context.Context, projectID string, removeVolumes bool) error {
	err := s.deleteStack(ctx, projectID, removeVolumes)
	meta := map[string]any{"success": err == nil, "delete_volumes": removeVolumes}
	if err != nil {
		meta["error"] = err.Error()
	}
	s.audit(ctx, "stack.delete", "project:"+projectID, meta)
	return err
}

func (s *Service) deleteStack(ctx context.Context, projectID string, removeVolumes bool) error {
	if err := validateProjectID(projectID); err != nil {
		return err
	}
	if !s.acquire(projectID) {
		return ErrBusy
	}
	defer s.release(projectID)

	pending, err := s.store.ListDeploymentsByState(ctx, store.DeploymentPending, 0)
	if err != nil {
		return err
	}
	for _, d := range pending {
		if d.ProjectID == projectID {
			return fmt.Errorf("%w : %s", ErrBusy, d.ID)
		}
	}
	if err := s.stacks.Remove(ctx, StackName(projectID), removeVolumes); err != nil {
		return err
	}
	if s.networks != nil {
		// La stack est retirée : un réseau resté en place le sera au prochain
		// démarrage, et une nouvelle suppression le retente.
		if err := s.networks.Remove(ctx, projectID); err != nil {
			return fmt.Errorf("stack retirée, mais pas son réseau des services : %w", err)
		}
	}
	return nil
}

// Stack est la stack en place d'un projet de ForgeNet.
type Stack struct {
	ProjectID  string
	Containers int // conteneurs, arrêtés compris
	Running    int // conteneurs en marche
}

// ListStacks liste les stacks de ForgeNet en place sur l'hôte, par projet.
// Les autres projets Compose de l'hôte, sans le préfixe, sont ignorés.
func (s *Service) ListStacks(ctx context.Context) ([]Stack, error) {
	projects, err := s.stacks.Projects(ctx)
	if err != nil {
		return nil, err
	}
	stacks := make([]Stack, 0, len(projects))
	for _, p := range projects {
		id, ok := ProjectIDOf(p.Name)
		if !ok {
			continue
		}
		stacks = append(stacks, Stack{ProjectID: id, Containers: p.Containers, Running: p.Running})
	}
	sort.Slice(stacks, func(i, j int) bool { return stacks[i].ProjectID < stacks[j].ProjectID })
	return stacks, nil
}

// ProjectIDOf renvoie le projet ForgeNet d'un projet Compose de l'hôte ; faux
// pour un projet Compose qui n'est pas une stack de ForgeNet.
func ProjectIDOf(stack string) (string, bool) {
	id, ok := strings.CutPrefix(stack, stackPrefix)
	if !ok || !ValidProjectID(id) {
		return "", false
	}
	return id, true
}

// ValidProjectID indique si id peut identifier un projet.
func ValidProjectID(id string) bool {
	return projectIDPattern.MatchString(id)
}

func validateProjectID(id string) error {
	if !ValidProjectID(id) {
		return fmt.Errorf("%w : identifiant de projet %q (minuscules, chiffres, « _ » et « - », 63 caractères au plus)", ErrInvalid, id)
	}
	return nil
}

func (s *Service) acquire(projectID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy[projectID] {
		return false
	}
	s.busy[projectID] = true
	return true
}

func (s *Service) release(projectID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.busy, projectID)
}

func (s *Service) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) audit(ctx context.Context, action, resource string, meta map[string]any) {
	if s.auditor != nil {
		_ = s.auditor.Log(ctx, action, resource, meta)
	}
}

// checkHealthy vérifie qu'après le déploiement chaque conteneur tourne, et que
// ceux qui ont une sonde de santé sont sains.
func checkHealthy(services []compose.Service) error {
	if len(services) == 0 {
		return errors.New("aucun conteneur après le déploiement")
	}
	for _, svc := range services {
		if svc.State != orchestrator.StateRunning {
			return fmt.Errorf("service %s : conteneur %s", svc.Service, svc.State)
		}
		if svc.Health != "" && svc.Health != "healthy" {
			return fmt.Errorf("service %s : santé %s", svc.Service, svc.Health)
		}
	}
	return nil
}

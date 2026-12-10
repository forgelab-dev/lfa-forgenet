// Package servicenet rend une base installée depuis le Marketplace joignable
// par les autres applications du serveur (ADR-0018, #123).
//
// Chaque installation qui déclare un port tcp a son réseau interne,
// forgenet-svc-<projet> : il ne mène nulle part hors du serveur, Caddy n'y est
// jamais branché, et seuls les services qui portent ce port y entrent, sous
// l'alias <service>.<projet>.forgenet.internal. Le reste de la stack garde son
// propre réseau.
//
// Une application n'entre sur ce réseau que par un geste de l'administrateur
// (« relier à une base », Link), inscrit au journal d'audit et réversible
// (Unlink) : on relie un service de l'application, pas toute sa stack.
//
// La base de données est la source de vérité : le dernier déploiement d'un
// projet dit quels services brancher, et la table des liaisons quels
// services d'application y joindre. Toutes les opérations passent par un
// seul verrou.
package servicenet

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

var (
	// ErrInvalid indique un projet ou un service dont le nom ne peut pas
	// former un alias DNS, ou une application reliée à elle-même.
	ErrInvalid = errors.New("nom de projet ou de service invalide pour le réseau des services")
	// ErrNotDeployed indique un service sans conteneur dans la stack de son projet.
	ErrNotDeployed = errors.New("service non déployé")
	// ErrNotLinkable indique un projet qui n'est pas une base joignable : son
	// dernier déploiement ne déclare aucun port tcp.
	ErrNotLinkable = errors.New("ce projet n'est pas une base joignable depuis une autre application")
)

// NetworkLabels marquent les réseaux des services créés par ForgeNet : un
// réseau du même nom sans elles est refusé (ADR-0008, ADR-0018).
var NetworkLabels = map[string]string{"forgenet.managed": "service"}

const (
	networkPrefix = "forgenet-svc-"
	// aliasSuffix a la même forme que l'alias des domaines (ADR-0008) :
	// « .internal » ne peut désigner aucun domaine public.
	aliasSuffix = ".forgenet.internal"
)

// dnsLabel suit la règle des noms que résout le DNS de Docker : minuscules,
// chiffres, « _ » et « - », sans tiret au bord, 63 caractères au plus.
var dnsLabel = regexp.MustCompile(`^[a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?$`)

// Network gère les réseaux ; *docker.Engine en est l'implémentation.
type Network interface {
	EnsureInternalNetwork(ctx context.Context, name string, labels map[string]string) error
	ConnectToNetwork(ctx context.Context, network, containerID string, aliases []string) error
	DisconnectFromNetwork(ctx context.Context, network, containerID string) error
	RemoveNetwork(ctx context.Context, name string, labels map[string]string) error
	ListNetworks(ctx context.Context, labels map[string]string) ([]string, error)
}

// Stacks lit les stacks de l'hôte ; *compose.Engine en est l'implémentation.
type Stacks interface {
	Services(ctx context.Context, project string) ([]compose.Service, error)
	Projects(ctx context.Context) ([]compose.Project, error)
}

// Deployments lit l'historique ; store.DeploymentStore en est l'implémentation.
type Deployments interface {
	ListDeployments(ctx context.Context, projectID string, limit, offset int) ([]*store.Deployment, error)
}

// Service branche les bases sur leur réseau des services, et les
// applications reliées à ces bases.
type Service struct {
	mu          sync.Mutex
	network     Network
	stacks      Stacks
	deployments Deployments
	links       store.ServiceLinkStore
	auditor     audit.Auditor
	logger      zerolog.Logger

	retry    time.Duration // premier délai entre deux réconciliations ratées
	stop     chan struct{}
	stopOnce sync.Once
	started  chan struct{}
	done     chan struct{}
}

// New crée le service.
func New(n Network, stacks Stacks, deployments Deployments, links store.ServiceLinkStore, auditor audit.Auditor, logger zerolog.Logger) *Service {
	return &Service{
		network: n, stacks: stacks, deployments: deployments, links: links, auditor: auditor,
		logger:  logger.With().Str("component", "servicenet").Logger(),
		retry:   5 * time.Second,
		stop:    make(chan struct{}),
		started: make(chan struct{}),
		done:    make(chan struct{}),
	}
}

// WithRetry change le premier délai entre deux réconciliations ratées, pour les tests.
func (s *Service) WithRetry(d time.Duration) *Service {
	s.retry = d
	return s
}

// NetworkName renvoie le réseau des services d'un projet.
func NetworkName(projectID string) string {
	return networkPrefix + projectID
}

// Alias renvoie le nom DNS d'un service sur le réseau de sa base.
func Alias(projectID, service string) string {
	return service + "." + projectID + aliasSuffix
}

// Attach crée le réseau interne du projet et y branche ses services tcp. Il
// renvoie une ligne par service, à écrire au journal du déploiement : où les
// autres applications le joignent.
func (s *Service) Attach(ctx context.Context, projectID string, services []store.TCPService) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.attach(ctx, projectID, services)
}

// Remove suit la suppression de la stack d'un projet. Ses liaisons, comme
// base ou comme application, sont effacées d'abord et inscrites au journal
// d'audit ; puis ce qui reste sur le réseau du projet est débranché et le
// réseau retiré. Un réseau absent n'est pas une erreur.
func (s *Service) Remove(ctx context.Context, projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	errs := []error{s.forgetLinks(ctx, projectID)}
	errs = append(errs, s.network.RemoveNetwork(ctx, NetworkName(projectID), NetworkLabels))
	return errors.Join(errs...)
}

// Reconcile remet les réseaux d'accord avec la base : chaque stack en place
// dont le dernier déploiement a des services tcp est rebranchée, chaque
// application reliée à une base en place aussi, et le réseau d'une stack
// disparue est retiré. Chaque étape est tentée ; les erreurs sont renvoyées
// ensemble.
func (s *Service) Reconcile(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projects, err := s.stacks.Projects(ctx)
	if err != nil {
		return err
	}
	var errs []error
	inPlace := map[string]bool{}
	attached := map[string]bool{} // bases dont le réseau est en place
	for _, p := range projects {
		id, ok := deploy.ProjectIDOf(p.Name)
		if !ok {
			continue
		}
		inPlace[id] = true
		latest, err := s.deployments.ListDeployments(ctx, id, 1, 0)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s : %w", id, err))
			continue
		}
		if len(latest) == 0 || len(latest[0].TCPServices) == 0 {
			continue
		}
		if _, err := s.attach(ctx, id, latest[0].TCPServices); err != nil {
			errs = append(errs, fmt.Errorf("%s : %w", id, err))
			continue
		}
		attached[id] = true
	}

	// Une liaison dont la base ou l'application n'est plus en place est
	// gardée : elle reprend quand la stack revient.
	links, err := s.links.ListServiceLinks(ctx, "")
	if err != nil {
		errs = append(errs, err)
	}
	for _, l := range links {
		if !attached[l.DatabaseProjectID] || !inPlace[l.AppProjectID] {
			continue
		}
		if err := s.connectLink(ctx, l); err != nil {
			errs = append(errs, fmt.Errorf("liaison %s : %w", l.ID, err))
		}
	}

	networks, err := s.network.ListNetworks(ctx, NetworkLabels)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	for _, name := range networks {
		id, ok := strings.CutPrefix(name, networkPrefix)
		if !ok || inPlace[id] {
			continue
		}
		if err := s.network.RemoveNetwork(ctx, name, NetworkLabels); err != nil {
			errs = append(errs, fmt.Errorf("réseau orphelin %s : %w", name, err))
		}
	}
	return errors.Join(errs...)
}

// Start réconcilie au démarrage du serveur, et recommence avec un délai
// croissant tant que Docker ne répond pas. Shutdown l'arrête.
func (s *Service) Start() error {
	close(s.started)
	defer close(s.done)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-s.stop:
			cancel()
		case <-ctx.Done():
		}
	}()

	delay := s.retry
	for {
		err := s.Reconcile(ctx)
		if err == nil {
			s.logger.Info().Msg("réseaux des services réconciliés avec Docker")
			return nil
		}
		if ctx.Err() != nil {
			return nil
		}
		s.logger.Warn().Err(err).Dur("nouvel_essai", delay).Msg("réconciliation des réseaux des services incomplète")
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, time.Minute)
	}
}

// Shutdown arrête la réconciliation en cours.
func (s *Service) Shutdown(ctx context.Context) error {
	s.stopOnce.Do(func() { close(s.stop) })
	select {
	case <-s.started:
	default:
		return nil // Start n'a jamais tourné : rien à attendre.
	}
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) attach(ctx context.Context, projectID string, services []store.TCPService) ([]string, error) {
	if !deploy.ValidProjectID(projectID) || !dnsLabel.MatchString(projectID) {
		return nil, fmt.Errorf("%w : projet %q", ErrInvalid, projectID)
	}
	for _, svc := range services {
		if !dnsLabel.MatchString(svc.Service) {
			return nil, fmt.Errorf("%w : service %q", ErrInvalid, svc.Service)
		}
	}

	containers, err := s.stacks.Services(ctx, deploy.StackName(projectID))
	if err != nil {
		return nil, err
	}
	// Tout est vérifié avant de créer le réseau : un service manquant ne
	// laisse pas un réseau vide derrière lui.
	byService := map[string][]string{}
	for _, c := range containers {
		byService[c.Service] = append(byService[c.Service], c.ID)
	}
	for _, svc := range services {
		if len(byService[svc.Service]) == 0 {
			return nil, fmt.Errorf("%w : %s sans conteneur dans le projet %s", ErrNotDeployed, svc.Service, projectID)
		}
	}

	name := NetworkName(projectID)
	if err := s.network.EnsureInternalNetwork(ctx, name, NetworkLabels); err != nil {
		return nil, err
	}
	lines := make([]string, 0, len(services))
	for _, svc := range services {
		alias := Alias(projectID, svc.Service)
		for _, id := range byService[svc.Service] {
			if err := s.network.ConnectToNetwork(ctx, name, id, []string{alias}); err != nil {
				return nil, err
			}
		}
		lines = append(lines, fmt.Sprintf("%s joignable à %s:%d", svc.Service, alias, svc.Port))
	}
	return lines, nil
}

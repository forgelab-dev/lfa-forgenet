package servicenet

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// rollbackTimeout borne l'annulation d'une liaison ratée, faite même si
// l'appel est annulé.
const rollbackTimeout = 30 * time.Second

// LinkRequest décrit le service d'une application à relier à une base.
type LinkRequest struct {
	DatabaseProjectID string
	AppProjectID      string
	AppService        string
	CreatedBy         string // ex: "user:usr_…"
}

// Link relie le service d'une application à une base : ses conteneurs entrent
// sur le réseau des services de la base, et lui seul (ADR-0018). Il renvoie
// la liaison et les adresses où le service joint la base. En cas d'échec,
// rien n'est enregistré ni branché. Le geste est inscrit au journal d'audit,
// réussi ou non.
func (s *Service) Link(ctx context.Context, req LinkRequest) (*store.ServiceLink, []string, error) {
	l, addresses, err := s.link(ctx, req)
	meta := map[string]any{
		"success":             err == nil,
		"database_project_id": req.DatabaseProjectID,
		"app_project_id":      req.AppProjectID,
		"app_service":         req.AppService,
	}
	resource := "project:" + req.DatabaseProjectID
	if err != nil {
		meta["error"] = err.Error()
	} else {
		resource = "service_link:" + l.ID
	}
	s.audit(ctx, "service.link", resource, meta)
	return l, addresses, err
}

func (s *Service) link(ctx context.Context, req LinkRequest) (*store.ServiceLink, []string, error) {
	if err := checkLink(req); err != nil {
		return nil, nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tcp, err := s.tcpServices(ctx, req.DatabaseProjectID)
	if err != nil {
		return nil, nil, err
	}
	// La base est (re)branchée sur son réseau avant d'y faire entrer
	// l'application : la liaison ne vise jamais un réseau vide.
	if _, err := s.attach(ctx, req.DatabaseProjectID, tcp); err != nil {
		return nil, nil, err
	}
	containers, err := s.containers(ctx, req.AppProjectID, req.AppService)
	if err != nil {
		return nil, nil, err
	}
	if len(containers) == 0 {
		return nil, nil, fmt.Errorf("%w : %s dans le projet %s", ErrNotDeployed, req.AppService, req.AppProjectID)
	}

	l := &store.ServiceLink{
		ID: ids.New("lnk"), DatabaseProjectID: req.DatabaseProjectID,
		AppProjectID: req.AppProjectID, AppService: req.AppService, CreatedBy: req.CreatedBy,
	}
	// L'enregistrement réserve la liaison : un doublon s'arrête ici (store.ErrConflict).
	if err := s.links.CreateServiceLink(ctx, l); err != nil {
		return nil, nil, err
	}
	network := NetworkName(req.DatabaseProjectID)
	var connected []string
	for _, id := range containers {
		if err := s.network.ConnectToNetwork(ctx, network, id, nil); err != nil {
			s.rollbackLink(l, connected)
			return nil, nil, err
		}
		connected = append(connected, id)
	}
	return l, Addresses(req.DatabaseProjectID, tcp), nil
}

// rollbackLink défait une liaison ratée : elle est effacée, et les
// conteneurs déjà branchés sont débranchés.
func (s *Service) rollbackLink(l *store.ServiceLink, connected []string) {
	ctx, cancel := context.WithTimeout(context.Background(), rollbackTimeout)
	defer cancel()
	if err := s.links.DeleteServiceLink(ctx, l.ID); err != nil {
		s.logger.Error().Err(err).Str("link_id", l.ID).Msg("annulation de la liaison : liaison non effacée")
	}
	for _, id := range connected {
		if err := s.network.DisconnectFromNetwork(ctx, NetworkName(l.DatabaseProjectID), id); err != nil {
			s.logger.Error().Err(err).Str("container_id", id).Msg("annulation de la liaison : conteneur non débranché")
		}
	}
}

// Unlink défait une liaison : les conteneurs du service quittent le réseau de
// la base, puis la liaison est effacée. Si Docker refuse, rien ne change. Le
// geste est inscrit au journal d'audit, réussi ou non.
func (s *Service) Unlink(ctx context.Context, id string) error {
	l, err := s.unlink(ctx, id)
	meta := map[string]any{"success": err == nil}
	if l != nil {
		meta["database_project_id"] = l.DatabaseProjectID
		meta["app_project_id"] = l.AppProjectID
		meta["app_service"] = l.AppService
	}
	if err != nil {
		meta["error"] = err.Error()
	}
	s.audit(ctx, "service.unlink", "service_link:"+id, meta)
	return err
}

func (s *Service) unlink(ctx context.Context, id string) (*store.ServiceLink, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, err := s.links.GetServiceLink(ctx, id)
	if err != nil {
		return nil, err
	}
	containers, err := s.containers(ctx, l.AppProjectID, l.AppService)
	if err != nil {
		return l, err
	}
	network := NetworkName(l.DatabaseProjectID)
	for _, c := range containers {
		if err := s.network.DisconnectFromNetwork(ctx, network, c); err != nil {
			return l, err
		}
	}
	if err := s.links.DeleteServiceLink(ctx, id); err != nil {
		// Débranché mais toujours en base : on rebranche, pour que l'état
		// suive la base. La réconciliation du démarrage le refera sinon.
		if relinkErr := s.connectLink(context.WithoutCancel(ctx), l); relinkErr != nil {
			s.logger.Error().Err(relinkErr).Str("link_id", id).Msg("déliaison annulée : service non rebranché")
		}
		return l, err
	}
	return l, nil
}

// ListLinks liste les liaisons où le projet est la base ou l'application ;
// projectID vide liste tout.
func (s *Service) ListLinks(ctx context.Context, projectID string) ([]*store.ServiceLink, error) {
	return s.links.ListServiceLinks(ctx, projectID)
}

// DatabaseAddresses renvoie les adresses où une base se joint
// (« service.projet.forgenet.internal:port »), d'après son dernier
// déploiement. ErrNotLinkable : le projet n'est pas une base joignable.
func (s *Service) DatabaseAddresses(ctx context.Context, projectID string) ([]string, error) {
	tcp, err := s.tcpServices(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return Addresses(projectID, tcp), nil
}

// Relink rebranche les services d'une application reliés à une base, par
// exemple après un déploiement qui a recréé leurs conteneurs. Chaque liaison
// est tentée ; les erreurs sont renvoyées ensemble.
func (s *Service) Relink(ctx context.Context, appProjectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	links, err := s.links.ListServiceLinks(ctx, appProjectID)
	if err != nil {
		return err
	}
	var errs []error
	for _, l := range links {
		if l.AppProjectID != appProjectID {
			continue
		}
		if err := s.connectLink(ctx, l); err != nil {
			errs = append(errs, fmt.Errorf("liaison à %s : %w", l.DatabaseProjectID, err))
		}
	}
	return errors.Join(errs...)
}

// Addresses renvoie les adresses des services tcp d'une base.
func Addresses(projectID string, services []store.TCPService) []string {
	out := make([]string, 0, len(services))
	for _, svc := range services {
		out = append(out, Alias(projectID, svc.Service)+":"+strconv.Itoa(svc.Port))
	}
	return out
}

// forgetLinks efface les liaisons d'un projet dont la stack est supprimée,
// et les inscrit au journal d'audit.
func (s *Service) forgetLinks(ctx context.Context, projectID string) error {
	links, err := s.links.ListServiceLinks(ctx, projectID)
	if err != nil {
		return err
	}
	var errs []error
	for _, l := range links {
		err := s.links.DeleteServiceLink(ctx, l.ID)
		if errors.Is(err, store.ErrNotFound) {
			err = nil
		}
		meta := map[string]any{
			"success":             err == nil,
			"database_project_id": l.DatabaseProjectID,
			"app_project_id":      l.AppProjectID,
			"app_service":         l.AppService,
			"reason":              "stack " + projectID + " supprimée",
		}
		if err != nil {
			meta["error"] = err.Error()
			errs = append(errs, err)
		}
		s.audit(ctx, "service.unlink", "service_link:"+l.ID, meta)
	}
	return errors.Join(errs...)
}

// connectLink branche les conteneurs du service d'une liaison sur le réseau
// de sa base. Un service sans conteneur n'est pas une erreur : il le sera à
// son prochain déploiement.
func (s *Service) connectLink(ctx context.Context, l *store.ServiceLink) error {
	containers, err := s.containers(ctx, l.AppProjectID, l.AppService)
	if err != nil {
		return err
	}
	for _, id := range containers {
		if err := s.network.ConnectToNetwork(ctx, NetworkName(l.DatabaseProjectID), id, nil); err != nil {
			return err
		}
	}
	return nil
}

// tcpServices lit les services tcp du dernier déploiement d'une base.
func (s *Service) tcpServices(ctx context.Context, projectID string) ([]store.TCPService, error) {
	latest, err := s.deployments.ListDeployments(ctx, projectID, 1, 0)
	if err != nil {
		return nil, err
	}
	if len(latest) == 0 || len(latest[0].TCPServices) == 0 {
		return nil, fmt.Errorf("%w : %s", ErrNotLinkable, projectID)
	}
	return latest[0].TCPServices, nil
}

func (s *Service) containers(ctx context.Context, projectID, service string) ([]string, error) {
	all, err := s.stacks.Services(ctx, deploy.StackName(projectID))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, c := range all {
		if c.Service == service {
			out = append(out, c.ID)
		}
	}
	return out, nil
}

func (s *Service) audit(ctx context.Context, action, resource string, meta map[string]any) {
	if s.auditor != nil {
		_ = s.auditor.Log(ctx, action, resource, meta)
	}
}

// checkLink vérifie les noms : ils forment le nom du réseau et des alias.
func checkLink(req LinkRequest) error {
	for _, p := range []string{req.DatabaseProjectID, req.AppProjectID} {
		if !deploy.ValidProjectID(p) || !dnsLabel.MatchString(p) {
			return fmt.Errorf("%w : projet %q", ErrInvalid, p)
		}
	}
	if !dnsLabel.MatchString(req.AppService) {
		return fmt.Errorf("%w : service %q", ErrInvalid, req.AppService)
	}
	if req.DatabaseProjectID == req.AppProjectID {
		return fmt.Errorf("%w : une application ne se relie pas à elle-même", ErrInvalid)
	}
	return nil
}

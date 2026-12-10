package grpc

import (
	"context"
	"errors"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// ServiceLinkServiceServer expose les liaisons de servicenet.Service selon le
// contrat forgenet.v1.ServiceLinkService. Tout le service est réservé aux
// administrateurs (règle par défaut d'auth.Guard).
type ServiceLinkServiceServer struct {
	forgenetv1.UnimplementedServiceLinkServiceServer
	links  *servicenet.Service
	logger zerolog.Logger
}

var _ forgenetv1.ServiceLinkServiceServer = (*ServiceLinkServiceServer)(nil)

// NewServiceLinkServiceServer instancie le service gRPC des liaisons.
func NewServiceLinkServiceServer(links *servicenet.Service, logger zerolog.Logger) *ServiceLinkServiceServer {
	return &ServiceLinkServiceServer{links: links, logger: logger.With().Str("component", "grpc.service_link_service").Logger()}
}

// ListServiceLinks liste les liaisons, d'un projet ou de toutes.
func (s *ServiceLinkServiceServer) ListServiceLinks(ctx context.Context, req *forgenetv1.ListServiceLinksRequest) (*forgenetv1.ListServiceLinksResponse, error) {
	list, err := s.links.ListLinks(ctx, req.GetProjectId())
	if err != nil {
		return nil, s.toStatus(err, "liste des liaisons")
	}
	// Les adresses se lisent une fois par base, pas une fois par liaison.
	addresses := map[string][]string{}
	resp := &forgenetv1.ListServiceLinksResponse{Links: make([]*forgenetv1.ServiceLink, 0, len(list))}
	for _, l := range list {
		addrs, ok := addresses[l.DatabaseProjectID]
		if !ok {
			addrs, err = s.links.DatabaseAddresses(ctx, l.DatabaseProjectID)
			if err != nil && !errors.Is(err, servicenet.ErrNotLinkable) {
				return nil, s.toStatus(err, "adresses de la base")
			}
			addresses[l.DatabaseProjectID] = addrs
		}
		resp.Links = append(resp.Links, toProtoServiceLink(l, addrs))
	}
	return resp, nil
}

// AddServiceLink relie le service d'une application à une base.
func (s *ServiceLinkServiceServer) AddServiceLink(ctx context.Context, req *forgenetv1.AddServiceLinkRequest) (*forgenetv1.AddServiceLinkResponse, error) {
	l, addresses, err := s.links.Link(ctx, servicenet.LinkRequest{
		DatabaseProjectID: req.GetDatabaseProjectId(),
		AppProjectID:      req.GetAppProjectId(),
		AppService:        req.GetAppService(),
		CreatedBy:         "user:" + audit.UserIDFromContext(ctx),
	})
	if err != nil {
		return nil, s.toStatus(err, "ajout de la liaison")
	}
	return &forgenetv1.AddServiceLinkResponse{Link: toProtoServiceLink(l, addresses)}, nil
}

// RemoveServiceLink délie une application de sa base.
func (s *ServiceLinkServiceServer) RemoveServiceLink(ctx context.Context, req *forgenetv1.RemoveServiceLinkRequest) (*forgenetv1.RemoveServiceLinkResponse, error) {
	if err := s.links.Unlink(ctx, req.GetLinkId()); err != nil {
		return nil, s.toStatus(err, "retrait de la liaison")
	}
	return &forgenetv1.RemoveServiceLinkResponse{}, nil
}

func (s *ServiceLinkServiceServer) toStatus(err error, action string) error {
	switch {
	case errors.Is(err, servicenet.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, servicenet.ErrNotLinkable):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, servicenet.ErrNotDeployed):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.AlreadyExists, "ce service est déjà relié à cette base")
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "liaison introuvable")
	case errors.Is(err, docker.ErrAddressPoolExhausted):
		// Le message dit quoi faire : retirer des applications, ou élargir la
		// réserve d'adresses de Docker (ADR-0018).
		return status.Error(codes.ResourceExhausted, docker.ErrAddressPoolExhausted.Error())
	case errors.Is(err, docker.ErrForeignNetwork), errors.Is(err, orchestrator.ErrInvalidArgument):
		// Réseau usurpé, ou service que Docker ne peut pas brancher
		// (network_mode: host) : l'administrateur doit agir sur l'hôte.
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, compose.ErrUnavailable):
		return status.Error(codes.Unavailable, "docker compose indisponible sur l'hôte")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "appel annulé")
	default:
		s.logger.Error().Err(err).Str("action", action).Msg("échec du service des liaisons")
		return status.Error(codes.Internal, "erreur du service des liaisons")
	}
}

func toProtoServiceLink(l *store.ServiceLink, addresses []string) *forgenetv1.ServiceLink {
	return &forgenetv1.ServiceLink{
		Id:                l.ID,
		DatabaseProjectId: l.DatabaseProjectID,
		AppProjectId:      l.AppProjectID,
		AppService:        l.AppService,
		Addresses:         addresses,
		CreatedBy:         l.CreatedBy,
		CreatedAt:         timestamppb.New(l.CreatedAt),
	}
}

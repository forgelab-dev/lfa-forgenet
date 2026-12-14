package grpc

import (
	"context"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// TelemetryServiceServer expose la télémétrie opt-in selon le contrat
// forgenet.v1.TelemetryService, réservé aux administrateurs (ADR-0017).
type TelemetryServiceServer struct {
	forgenetv1.UnimplementedTelemetryServiceServer
	telemetry *telemetry.Service
	logger    zerolog.Logger
}

var _ forgenetv1.TelemetryServiceServer = (*TelemetryServiceServer)(nil)

// NewTelemetryServiceServer instancie le service gRPC de la télémétrie.
func NewTelemetryServiceServer(svc *telemetry.Service, logger zerolog.Logger) *TelemetryServiceServer {
	return &TelemetryServiceServer{telemetry: svc, logger: logger.With().Str("component", "grpc.telemetry_service").Logger()}
}

// GetTelemetryStatus dit si la télémétrie est activée, avec le message exact
// et son destinataire.
func (s *TelemetryServiceServer) GetTelemetryStatus(ctx context.Context, _ *forgenetv1.GetTelemetryStatusRequest) (*forgenetv1.GetTelemetryStatusResponse, error) {
	st, err := s.telemetry.Status(ctx)
	if err != nil {
		return nil, s.internal(err)
	}
	return telemetryStatus(st), nil
}

// EnableTelemetry active la télémétrie.
func (s *TelemetryServiceServer) EnableTelemetry(ctx context.Context, _ *forgenetv1.EnableTelemetryRequest) (*forgenetv1.EnableTelemetryResponse, error) {
	st, err := s.telemetry.Enable(ctx)
	if err != nil {
		return nil, s.internal(err)
	}
	return &forgenetv1.EnableTelemetryResponse{Status: telemetryStatus(st)}, nil
}

// DisableTelemetry désactive la télémétrie et demande l'effacement de
// l'identifiant au point de collecte.
func (s *TelemetryServiceServer) DisableTelemetry(ctx context.Context, _ *forgenetv1.DisableTelemetryRequest) (*forgenetv1.DisableTelemetryResponse, error) {
	forgotten, err := s.telemetry.Disable(ctx)
	if err != nil {
		return nil, s.internal(err)
	}
	st, err := s.telemetry.Status(ctx)
	if err != nil {
		return nil, s.internal(err)
	}
	return &forgenetv1.DisableTelemetryResponse{Status: telemetryStatus(st), Forgotten: forgotten}, nil
}

func (s *TelemetryServiceServer) internal(err error) error {
	s.logger.Error().Err(err).Msg("réglage de télémétrie illisible ou impossible à enregistrer")
	return status.Error(codes.Internal, "réglage de télémétrie indisponible")
}

func telemetryStatus(st telemetry.Status) *forgenetv1.GetTelemetryStatusResponse {
	resp := &forgenetv1.GetTelemetryStatusResponse{
		Enabled:  st.Enabled,
		Endpoint: st.Endpoint,
		Message: &forgenetv1.TelemetryMessage{
			Schema:  int32(st.Preview.Schema), //nolint:gosec // G115 : la constante telemetry.Schema, 1
			Id:      st.Preview.ID,
			Version: st.Preview.Version,
			Arch:    st.Preview.Arch,
		},
	}
	if st.Enabled {
		resp.EnabledAt = timestamppb.New(st.EnabledAt)
	}
	if st.LastSentAt != nil {
		resp.LastSentAt = timestamppb.New(*st.LastSentAt)
	}
	return resp
}

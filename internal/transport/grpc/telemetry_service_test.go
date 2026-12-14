package grpc_test

import (
	"context"
	"runtime"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
	transportGRPC "github.com/forgelab-dev/lfa-forgenet/internal/transport/grpc"
	"github.com/forgelab-dev/lfa-forgenet/internal/version"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// collectorStub tient lieu de point de collecte.
type collectorStub struct{ forgets []string }

func (c *collectorStub) Endpoint() string { return "https://telemetrie.exemple.org/v1/ping" }

func (c *collectorStub) Ping(context.Context, telemetry.Message) error { return nil }

func (c *collectorStub) Forget(_ context.Context, id string) error {
	c.forgets = append(c.forgets, id)
	return nil
}

type telemetryFixture struct {
	ts        *testServer
	client    forgenetv1.TelemetryServiceClient
	collector *collectorStub
	db        store.Store
}

func startTelemetryServer(t *testing.T) *telemetryFixture {
	t.Helper()
	f := &telemetryFixture{collector: &collectorStub{}}
	f.ts = startTestServer(t, &fakeEngine{}, func(srv *grpc.Server, db store.Store, auditor audit.Auditor) {
		f.db = db
		svc := telemetry.NewService(db.Telemetry(), f.collector, auditor, zerolog.Nop())
		forgenetv1.RegisterTelemetryServiceServer(srv, transportGRPC.NewTelemetryServiceServer(svc, zerolog.Nop()))
	})
	f.client = forgenetv1.NewTelemetryServiceClient(f.ts.conn)
	return f
}

func TestTelemetryService_AdminsOnly(t *testing.T) {
	f := startTelemetryServer(t)
	ctx := as(f.ts.memberToken)

	_, err := f.client.GetTelemetryStatus(ctx, &forgenetv1.GetTelemetryStatusRequest{})
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	_, err = f.client.EnableTelemetry(ctx, &forgenetv1.EnableTelemetryRequest{})
	assert.Equal(t, codes.PermissionDenied, status.Code(err), "un membre n'active pas la télémétrie")
	_, err = f.client.DisableTelemetry(ctx, &forgenetv1.DisableTelemetryRequest{})
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	_, err = f.db.Telemetry().GetTelemetry(context.Background())
	assert.ErrorIs(t, err, store.ErrNotFound)
}

func TestTelemetryService_ShowsTheExactMessageBeforeEnabling(t *testing.T) {
	f := startTelemetryServer(t)

	resp, err := f.client.GetTelemetryStatus(as(f.ts.adminToken), &forgenetv1.GetTelemetryStatusRequest{})
	require.NoError(t, err)
	assert.False(t, resp.GetEnabled())
	assert.Equal(t, "https://telemetrie.exemple.org/v1/ping", resp.GetEndpoint())
	assert.Equal(t, int32(1), resp.GetMessage().GetSchema())
	assert.Empty(t, resp.GetMessage().GetId(), "l'identifiant n'existe qu'après l'activation")
	assert.Equal(t, version.Version, resp.GetMessage().GetVersion())
	assert.Equal(t, runtime.GOARCH, resp.GetMessage().GetArch())
	assert.Nil(t, resp.GetEnabledAt())
	assert.Nil(t, resp.GetLastSentAt())
}

func TestTelemetryService_EnableThenDisable(t *testing.T) {
	f := startTelemetryServer(t)
	ctx := as(f.ts.adminToken)

	on, err := f.client.EnableTelemetry(ctx, &forgenetv1.EnableTelemetryRequest{})
	require.NoError(t, err)
	assert.True(t, on.GetStatus().GetEnabled())
	id := on.GetStatus().GetMessage().GetId()
	assert.True(t, telemetry.ValidInstallID(id))
	assert.NotNil(t, on.GetStatus().GetEnabledAt())

	off, err := f.client.DisableTelemetry(ctx, &forgenetv1.DisableTelemetryRequest{})
	require.NoError(t, err)
	assert.False(t, off.GetStatus().GetEnabled())
	assert.Empty(t, off.GetStatus().GetMessage().GetId())
	assert.True(t, off.GetForgotten())
	assert.Equal(t, []string{id}, f.collector.forgets)

	events, err := f.db.Audit().List(context.Background(), 50, 0)
	require.NoError(t, err)
	var actions []string
	for _, e := range events {
		if e.Resource == "telemetry" {
			actions = append(actions, e.Action)
			assert.NotEmpty(t, e.UserID, "le compte qui a agi est noté")
		}
	}
	assert.ElementsMatch(t, []string{"telemetry.enable", "telemetry.disable"}, actions)
}

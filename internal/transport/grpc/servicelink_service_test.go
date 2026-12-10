package grpc_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	transportGRPC "github.com/forgelab-dev/lfa-forgenet/internal/transport/grpc"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// linkNetwork simule les réseaux de Docker ; ensureErr est renvoyée à la
// création du réseau d'une base.
type linkNetwork struct {
	mu        sync.Mutex
	ensureErr error
}

func (n *linkNetwork) EnsureInternalNetwork(context.Context, string, map[string]string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ensureErr
}
func (*linkNetwork) ConnectToNetwork(context.Context, string, string, []string) error { return nil }
func (*linkNetwork) DisconnectFromNetwork(context.Context, string, string) error      { return nil }
func (*linkNetwork) RemoveNetwork(context.Context, string, map[string]string) error   { return nil }
func (*linkNetwork) ListNetworks(context.Context, map[string]string) ([]string, error) {
	return nil, nil
}

// linkStacks : une base « pg » (postgres) et une application « boutique » (web).
type linkStacks struct{}

func (linkStacks) Services(_ context.Context, project string) ([]compose.Service, error) {
	switch project {
	case "forgenet-pg":
		return []compose.Service{{ID: "c-pg", Service: "postgres"}}, nil
	case "forgenet-boutique":
		return []compose.Service{{ID: "c-web", Service: "web"}}, nil
	}
	return nil, nil
}

func (linkStacks) Projects(context.Context) ([]compose.Project, error) { return nil, nil }

// linkDeployments : seule « pg » déclare un port tcp.
type linkDeployments struct{}

func (linkDeployments) ListDeployments(_ context.Context, projectID string, _, _ int) ([]*store.Deployment, error) {
	if projectID == "pg" {
		return []*store.Deployment{{ProjectID: "pg", TCPServices: []store.TCPService{{Service: "postgres", Port: 5432}}}}, nil
	}
	return []*store.Deployment{{ProjectID: projectID}}, nil
}

type linkTestServer struct {
	*testServer
	links   forgenetv1.ServiceLinkServiceClient
	network *linkNetwork
}

func startLinkServer(t *testing.T) *linkTestServer {
	t.Helper()
	lts := &linkTestServer{network: &linkNetwork{}}
	lts.testServer = startTestServer(t, &fakeEngine{}, func(srv *grpc.Server, st store.Store, auditor audit.Auditor) {
		svc := servicenet.New(lts.network, linkStacks{}, linkDeployments{}, st.ServiceLinks(), auditor, zerolog.Nop())
		forgenetv1.RegisterServiceLinkServiceServer(srv, transportGRPC.NewServiceLinkServiceServer(svc, zerolog.Nop()))
	})
	lts.links = forgenetv1.NewServiceLinkServiceClient(lts.conn)
	return lts
}

func webToPGRequest() *forgenetv1.AddServiceLinkRequest {
	return &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "pg", AppProjectId: "boutique", AppService: "web"}
}

func TestServiceLinkService_AdminsOnly(t *testing.T) {
	ts := startLinkServer(t)

	calls := map[string]func(ctx context.Context) error{
		"List": func(ctx context.Context) error {
			_, err := ts.links.ListServiceLinks(ctx, &forgenetv1.ListServiceLinksRequest{})
			return err
		},
		"Add": func(ctx context.Context) error {
			_, err := ts.links.AddServiceLink(ctx, webToPGRequest())
			return err
		},
		"Remove": func(ctx context.Context) error {
			_, err := ts.links.RemoveServiceLink(ctx, &forgenetv1.RemoveServiceLinkRequest{LinkId: "lnk_absent"})
			return err
		},
	}
	for name, call := range calls {
		assert.Equal(t, codes.Unauthenticated, status.Code(call(context.Background())), "%s sans jeton", name)
		assert.Equal(t, codes.PermissionDenied, status.Code(call(as(ts.memberToken))), "%s par un membre", name)
		code := status.Code(call(as(ts.adminToken)))
		assert.NotContains(t, []codes.Code{codes.Unauthenticated, codes.PermissionDenied}, code, "%s par un admin", name)
	}
}

func TestServiceLinkService_AddListRemove(t *testing.T) {
	ts := startLinkServer(t)
	ctx := as(ts.adminToken)

	added, err := ts.links.AddServiceLink(ctx, webToPGRequest())
	require.NoError(t, err)
	l := added.GetLink()
	assert.True(t, strings.HasPrefix(l.GetId(), "lnk_"), l.GetId())
	assert.Equal(t, "pg", l.GetDatabaseProjectId())
	assert.Equal(t, "boutique", l.GetAppProjectId())
	assert.Equal(t, "web", l.GetAppService())
	assert.Equal(t, []string{"postgres.pg.forgenet.internal:5432"}, l.GetAddresses())
	assert.True(t, strings.HasPrefix(l.GetCreatedBy(), "user:usr_"), l.GetCreatedBy())
	assert.NotNil(t, l.GetCreatedAt())

	for _, project := range []string{"pg", "boutique", ""} {
		listed, err := ts.links.ListServiceLinks(ctx, &forgenetv1.ListServiceLinksRequest{ProjectId: project})
		require.NoError(t, err)
		require.Len(t, listed.GetLinks(), 1, "projet %q", project)
		assert.Equal(t, l.GetId(), listed.GetLinks()[0].GetId())
		assert.Equal(t, l.GetAddresses(), listed.GetLinks()[0].GetAddresses())
	}

	_, err = ts.links.RemoveServiceLink(ctx, &forgenetv1.RemoveServiceLinkRequest{LinkId: l.GetId()})
	require.NoError(t, err)
	listed, err := ts.links.ListServiceLinks(ctx, &forgenetv1.ListServiceLinksRequest{})
	require.NoError(t, err)
	assert.Empty(t, listed.GetLinks())

	events, err := ts.store.Audit().List(context.Background(), 10, 0)
	require.NoError(t, err)
	var actions []string
	for _, e := range events {
		actions = append(actions, e.Action+" "+e.Resource)
	}
	assert.Contains(t, actions, "service.link service_link:"+l.GetId())
	assert.Contains(t, actions, "service.unlink service_link:"+l.GetId())
}

func TestServiceLinkService_ErrorCodes(t *testing.T) {
	ts := startLinkServer(t)
	ctx := as(ts.adminToken)
	_, err := ts.links.AddServiceLink(ctx, webToPGRequest())
	require.NoError(t, err)

	cases := []struct {
		name string
		req  *forgenetv1.AddServiceLinkRequest
		want codes.Code
	}{
		{"déjà reliée", webToPGRequest(), codes.AlreadyExists},
		{"reliée à elle-même", &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "pg", AppProjectId: "pg", AppService: "postgres"}, codes.InvalidArgument},
		{"nom mal formé", &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "pg", AppProjectId: "Boutique", AppService: "web"}, codes.InvalidArgument},
		{"pas une base", &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "boutique", AppProjectId: "pg", AppService: "postgres"}, codes.FailedPrecondition},
		{"service non déployé", &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "pg", AppProjectId: "boutique", AppService: "api"}, codes.NotFound},
	}
	for _, c := range cases {
		_, err := ts.links.AddServiceLink(ctx, c.req)
		assert.Equal(t, c.want, status.Code(err), c.name)
	}

	_, err = ts.links.RemoveServiceLink(ctx, &forgenetv1.RemoveServiceLinkRequest{LinkId: "lnk_absent"})
	assert.Equal(t, codes.NotFound, status.Code(err))

	ts.network.mu.Lock()
	ts.network.ensureErr = fmt.Errorf("création du réseau forgenet-svc-pg : %w", docker.ErrAddressPoolExhausted)
	ts.network.mu.Unlock()
	_, err = ts.links.AddServiceLink(ctx, &forgenetv1.AddServiceLinkRequest{DatabaseProjectId: "pg", AppProjectId: "vitrine", AppService: "web"})
	assert.Equal(t, codes.ResourceExhausted, status.Code(err))
	assert.Contains(t, status.Convert(err).Message(), "réserve d'adresses", "le dashboard peut dire clairement l'erreur")
}

// Package transport_test vérifie, porte par porte, que chaque méthode de
// l'API et chaque route WebSocket applique son niveau d'accès (auth.Access).
package transport_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	grpcHealth "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/auth"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/health"
	"github.com/forgelab-dev/lfa-forgenet/internal/metrics"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
	"github.com/forgelab-dev/lfa-forgenet/internal/transport/connectapi"
	transportGRPC "github.com/forgelab-dev/lfa-forgenet/internal/transport/grpc"
	"github.com/forgelab-dev/lfa-forgenet/internal/transport/ws"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// services enregistre chaque service du contrat, sans implémentation : un
// appel qui passe le garde reçoit Unimplemented. Un service ajouté au contrat
// sans être ajouté ici fait échouer TestAccess_ToutEstClasse.
var services = map[string]func(grpc.ServiceRegistrar){
	"forgenet.v1.AuthService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterAuthServiceServer(r, forgenetv1.UnimplementedAuthServiceServer{})
	},
	"forgenet.v1.ContainerService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterContainerServiceServer(r, forgenetv1.UnimplementedContainerServiceServer{})
	},
	"forgenet.v1.DeploymentService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterDeploymentServiceServer(r, forgenetv1.UnimplementedDeploymentServiceServer{})
	},
	"forgenet.v1.DomainService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterDomainServiceServer(r, forgenetv1.UnimplementedDomainServiceServer{})
	},
	"forgenet.v1.MailService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterMailServiceServer(r, forgenetv1.UnimplementedMailServiceServer{})
	},
	"forgenet.v1.MarketplaceService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterMarketplaceServiceServer(r, forgenetv1.UnimplementedMarketplaceServiceServer{})
	},
	"forgenet.v1.MetricsService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterMetricsServiceServer(r, forgenetv1.UnimplementedMetricsServiceServer{})
	},
	"forgenet.v1.ServiceLinkService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterServiceLinkServiceServer(r, forgenetv1.UnimplementedServiceLinkServiceServer{})
	},
	"forgenet.v1.TeamService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterTeamServiceServer(r, forgenetv1.UnimplementedTeamServiceServer{})
	},
	"forgenet.v1.TelemetryService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterTelemetryServiceServer(r, forgenetv1.UnimplementedTelemetryServiceServer{})
	},
	"forgenet.v1.UpdateService": func(r grpc.ServiceRegistrar) {
		forgenetv1.RegisterUpdateServiceServer(r, forgenetv1.UnimplementedUpdateServiceServer{})
	},
}

// method est une méthode lue dans les descripteurs du contrat.
type method struct {
	name      string // « /paquet.Service/Méthode »
	streaming bool   // flux du serveur
}

// contract lit toutes les méthodes des paquets servis : celui de ForgeNet et
// la santé gRPC.
func contract(t *testing.T) []method {
	t.Helper()
	var methods []method
	for _, pkg := range []protoreflect.FullName{"forgenet.v1", "grpc.health.v1"} {
		protoregistry.GlobalFiles.RangeFilesByPackage(pkg, func(fd protoreflect.FileDescriptor) bool {
			for i := range fd.Services().Len() {
				svc := fd.Services().Get(i)
				for j := range svc.Methods().Len() {
					m := svc.Methods().Get(j)
					require.False(t, m.IsStreamingClient(), "flux du client non prévu par ce test : %s", m.FullName())
					methods = append(methods, method{
						name:      "/" + string(svc.FullName()) + "/" + string(m.Name()),
						streaming: m.IsStreamingServer(),
					})
				}
			}
			return true
		})
	}
	slices.SortFunc(methods, func(a, b method) int { return strings.Compare(a.name, b.name) })
	return methods
}

func TestAccess_ToutEstClasse(t *testing.T) {
	access := auth.Access()
	methods := contract(t)
	require.Len(t, methods, 61, "58 méthodes de ForgeNet et 3 de la santé gRPC : un ajout doit passer par ce test")

	inContract := map[string]bool{}
	for _, m := range methods {
		inContract[m.name] = true
		_, ok := access[m.name]
		assert.True(t, ok, "%s n'est pas classée dans auth.Access : public, membre ou administrateur ?", m.name)
		if svc := strings.Split(m.name, "/")[1]; svc != "grpc.health.v1.Health" {
			assert.Contains(t, services, svc, "service à enregistrer dans services, plus haut")
		}
	}
	for name := range access {
		if !strings.HasPrefix(name, "GET /ws/") {
			assert.True(t, inContract[name], "%s est classée mais n'existe plus dans le contrat", name)
		}
	}
}

// Le tableau publié dans la documentation est celui du code.
func TestAccess_DocumentationAJour(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "securite", "droits.md"))
	require.NoError(t, err)
	row := regexp.MustCompile("(?m)^\\| `([^`]+)` \\| (public|membre|administrateur) \\|$")
	documented := map[string]string{}
	for _, m := range row.FindAllStringSubmatch(string(b), -1) {
		_, dup := documented[m[1]]
		require.False(t, dup, "%s apparaît deux fois", m[1])
		documented[m[1]] = m[2]
	}
	expected := map[string]string{}
	for name, level := range auth.Access() {
		expected[name] = level.String()
	}
	assert.Equal(t, expected, documented, "docs/securite/droits.md ne correspond plus à auth.Access")
}

// client borne chaque requête : un blocage échoue vite au lieu de pendre.
var client = &http.Client{Timeout: 10 * time.Second}

// caller est une identité de test.
type caller struct {
	name  string
	token string
	// valid : le jeton ouvre une session ; sinon il doit être refusé partout.
	valid bool
	role  store.Role
}

// fixture : les trois portes du serveur devant une vraie base.
type fixture struct {
	callers []caller
	grpc    *grpc.ClientConn
	connect string
	ws      string
}

func setup(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	st, err := sqlite.Open(ctx, config.DatabaseConfig{Path: ":memory:", BusyTimeout: 2 * time.Second, MaxOpenConns: 1})
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })
	authSvc := auth.NewService(st, config.AuthConfig{JWTSecret: "secret-de-test-d-au-moins-32-caracteres"},
		audit.NewAuditor(st.Audit(), zerolog.Nop()))

	user := func(name string, role store.Role) *store.User {
		u, err := authSvc.Register(ctx, name, name+"@forgenet.test", "motdepasse-de-test", role)
		require.NoError(t, err)
		return u
	}
	token := func(u *store.User, ttl time.Duration) (string, *store.Session) {
		tok, session, err := authSvc.CreateAPIToken(ctx, u.ID, u.Username, "", ttl)
		require.NoError(t, err)
		return tok, session
	}
	admin, member := user("admin", store.RoleAdmin), user("membre", store.RoleMember)
	adminToken, _ := token(admin, time.Hour)
	memberToken, _ := token(member, time.Hour)

	// Un administrateur suspendu : même son rôle ne doit plus rien ouvrir.
	suspended := user("suspendu", store.RoleAdmin)
	suspendedToken, _ := token(suspended, time.Hour)
	_, _, err = authSvc.SuspendAccount(ctx, admin.ID, suspended.ID)
	require.NoError(t, err)
	// Un jeton révoqué, d'un administrateur toujours actif.
	revokedToken, revokedSession := token(admin, time.Hour)
	require.NoError(t, authSvc.RevokeSession(ctx, revokedSession.ID))
	// Un jeton expiré, d'un administrateur toujours actif.
	expiredToken, _ := token(admin, time.Millisecond)
	time.Sleep(20 * time.Millisecond)

	guard := auth.NewGuard(authSvc, auth.DefaultPolicy(), zerolog.Nop())

	// Porte gRPC : le vrai serveur et ses intercepteurs.
	grpcServer := transportGRPC.NewServer(config.ServerConfig{}, health.NewService(), guard, zerolog.Nop())
	connectAPI := connectapi.New(guard, zerolog.Nop())
	for _, register := range services {
		register(grpcServer.GRPCServer())
		register(connectAPI.Registrar())
	}
	lis := bufconn.Listen(1 << 20)
	go func() { _ = grpcServer.GRPCServer().Serve(lis) }()
	t.Cleanup(grpcServer.GRPCServer().Stop)
	conn, err := grpc.NewClient("passthrough:///forgenet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	// Portes Connect et WebSocket, sur le serveur HTTP.
	mux := http.NewServeMux()
	connectAPI.Mount(mux)
	streams := ws.NewMetricsHandler(ws.Config{
		Auth:         authSvc,
		NewHost:      func() ws.HostCollector { return host{} },
		NewContainer: func(string) ws.ContainerCollector { return container{} },
		Sweeps:       sweeps{},
		Logger:       zerolog.Nop(),
	})
	streams.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Cleanup(streams.Close)

	return fixture{
		callers: []caller{
			{name: "sans jeton"},
			{name: "jeton illisible", token: "pas-un-jeton"},
			{name: "membre", token: memberToken, valid: true, role: store.RoleMember},
			{name: "administrateur", token: adminToken, valid: true, role: store.RoleAdmin},
			{name: "compte suspendu", token: suspendedToken},
			{name: "jeton révoqué", token: revokedToken},
			{name: "jeton expiré", token: expiredToken},
		},
		grpc:    conn,
		connect: srv.URL,
		ws:      srv.URL,
	}
}

// expected renvoie le code attendu par la porte, ou codes.OK quand l'appel
// doit passer le garde.
func expected(level auth.Level, c caller) codes.Code {
	switch {
	case level == auth.LevelPublic:
		return codes.OK
	case !c.valid:
		return codes.Unauthenticated
	case level == auth.LevelAdmin && c.role != store.RoleAdmin:
		return codes.PermissionDenied
	default:
		return codes.OK
	}
}

// passed : le garde a laissé passer (le service, non implémenté, répond
// alors autre chose qu'un refus d'accès).
func passed(code codes.Code) bool {
	return code != codes.Unauthenticated && code != codes.PermissionDenied
}

func TestAccess_PorteGRPC(t *testing.T) {
	f := setup(t)
	for _, m := range contract(t) {
		level := auth.LevelOf(m.name)
		for _, c := range f.callers {
			t.Run(m.name+"/"+c.name, func(t *testing.T) {
				code := callGRPC(t, f.grpc, m, c.token)
				want := expected(level, c)
				if want == codes.OK {
					assert.True(t, passed(code), "%s (%s) refusé à %s : %s", m.name, level, c.name, code)
				} else {
					assert.Equal(t, want, code, "%s (%s) pour %s", m.name, level, c.name)
				}
			})
		}
	}
}

func TestAccess_PorteConnect(t *testing.T) {
	f := setup(t)
	for _, m := range contract(t) {
		if strings.HasPrefix(m.name, "/grpc.health.v1.") {
			continue // la santé n'est servie qu'en gRPC (et en HTTP par /healthz)
		}
		level := auth.LevelOf(m.name)
		for _, c := range f.callers {
			t.Run(m.name+"/"+c.name, func(t *testing.T) {
				code := callConnect(t, f.connect, m, c.token)
				want := expected(level, c)
				if want == codes.OK {
					assert.True(t, passed(code), "%s (%s) refusé à %s : %s", m.name, level, c.name, code)
				} else {
					assert.Equal(t, want, code, "%s (%s) pour %s", m.name, level, c.name)
				}
			})
		}
	}
}

func TestAccess_RoutesWebSocket(t *testing.T) {
	f := setup(t)
	routes := map[string]string{
		auth.RouteMetricsSystem:        "/ws/v1/metrics/system",
		auth.RouteMetricsContainer:     "/ws/v1/metrics/containers/c1",
		auth.RouteMetricsAllContainers: "/ws/v1/metrics/containers",
	}
	for name := range auth.Access() {
		if strings.HasPrefix(name, "GET /ws/") {
			require.Contains(t, routes, name, "route WebSocket à essayer ici")
		}
	}
	for route, path := range routes {
		level := auth.LevelOf(route)
		require.NotEqual(t, auth.LevelPublic, level, "aucune route WebSocket n'est publique")
		for _, c := range f.callers {
			t.Run(route+"/"+c.name, func(t *testing.T) {
				req, err := http.NewRequest(http.MethodGet, f.ws+path, nil)
				require.NoError(t, err)
				if c.token != "" {
					req.Header.Set("Authorization", "Bearer "+c.token)
				}
				res, err := client.Do(req)
				require.NoError(t, err)
				_ = res.Body.Close()
				switch expected(level, c) {
				case codes.Unauthenticated:
					assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
				case codes.PermissionDenied:
					assert.Equal(t, http.StatusForbidden, res.StatusCode)
				default:
					// Le garde passé, la poignée de main manque à cette requête
					// simple : la route répond autre chose qu'un refus d'accès.
					assert.NotContains(t, []int{http.StatusUnauthorized, http.StatusForbidden}, res.StatusCode)
				}
			})
		}
	}
}

// callGRPC appelle la méthode avec un message vide et renvoie le code reçu.
func callGRPC(t *testing.T, conn *grpc.ClientConn, m method, token string) codes.Code {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if token != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
	}
	if !m.streaming {
		return status.Code(conn.Invoke(ctx, m.name, &emptypb.Empty{}, &emptypb.Empty{}))
	}
	stream, err := conn.NewStream(ctx, &grpc.StreamDesc{ServerStreams: true}, m.name)
	if err != nil {
		return status.Code(err)
	}
	if err := stream.SendMsg(&emptypb.Empty{}); err != nil {
		return status.Code(err)
	}
	_ = stream.CloseSend()
	// Health.Watch répond puis attend : le premier message suffit.
	if m.name == grpcHealth.Health_Watch_FullMethodName {
		var out grpcHealth.HealthCheckResponse
		return status.Code(stream.RecvMsg(&out))
	}
	return status.Code(stream.RecvMsg(&emptypb.Empty{}))
}

// connectCodes traduit le code d'erreur Connect (JSON) en code gRPC.
var connectCodes = map[string]codes.Code{
	"unauthenticated":   codes.Unauthenticated,
	"permission_denied": codes.PermissionDenied,
	"unimplemented":     codes.Unimplemented,
	"invalid_argument":  codes.InvalidArgument,
	"internal":          codes.Internal,
	"unavailable":       codes.Unavailable,
}

// callConnect appelle la méthode en Connect JSON, comme le dashboard, et
// renvoie le code reçu.
func callConnect(t *testing.T, base string, m method, token string) codes.Code {
	t.Helper()
	body, contentType := []byte(`{}`), "application/json"
	if m.streaming {
		body, contentType = envelope([]byte(`{}`)), "application/connect+json"
	}
	req, err := http.NewRequest(http.MethodPost, base+m.name, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	var payload []byte
	if m.streaming {
		// Flux : l'erreur est dans le message de fin.
		r := bufio.NewReader(res.Body)
		for {
			head := make([]byte, 5)
			_, err := io.ReadFull(r, head)
			require.NoError(t, err)
			payload = make([]byte, binary.BigEndian.Uint32(head[1:]))
			_, err = io.ReadFull(r, payload)
			require.NoError(t, err)
			if head[0]&0x02 != 0 {
				break
			}
		}
		var end struct {
			Error *struct{ Code string } `json:"error"`
		}
		require.NoError(t, json.Unmarshal(payload, &end))
		if end.Error == nil {
			return codes.OK
		}
		return connectCode(t, end.Error.Code)
	}
	if res.StatusCode == http.StatusOK {
		return codes.OK
	}
	payload, err = io.ReadAll(res.Body)
	require.NoError(t, err)
	var e struct{ Code string }
	require.NoError(t, json.Unmarshal(payload, &e), "%s", payload)
	return connectCode(t, e.Code)
}

func connectCode(t *testing.T, code string) codes.Code {
	t.Helper()
	c, ok := connectCodes[code]
	require.True(t, ok, "code Connect inattendu : %s", code)
	return c
}

func envelope(payload []byte) []byte {
	out := make([]byte, 5, 5+len(payload))
	binary.BigEndian.PutUint32(out[1:], uint32(len(payload))) //nolint:gosec // message de test
	return append(out, payload...)
}

// Collecteurs de mesures minimaux : une route WebSocket qui passe le garde
// prend une première mesure avant la poignée de main.
type host struct{}

func (host) Collect(context.Context) (metrics.Host, error) { return metrics.Host{}, nil }

type container struct{}

func (container) Collect(context.Context) (metrics.Container, error) { return metrics.Container{}, nil }

type sweeps struct{}

func (sweeps) LatestSweep() metrics.Sweep { return metrics.Sweep{At: time.Now()} }

func (sweeps) Subscribe() (<-chan time.Time, func()) { return make(chan time.Time), func() {} }

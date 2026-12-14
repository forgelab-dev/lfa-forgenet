package telemetry

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
	"github.com/forgelab-dev/lfa-forgenet/internal/version"
)

// fakeSender tient lieu de point de collecte.
type fakeSender struct {
	mu      sync.Mutex
	pings   []Message
	forgets []string
	fail    bool
}

func (f *fakeSender) Endpoint() string { return "https://telemetrie.exemple.org/v1/ping" }

func (f *fakeSender) Ping(_ context.Context, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pings = append(f.pings, m)
	if f.fail {
		return errors.New("hors ligne")
	}
	return nil
}

func (f *fakeSender) Forget(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forgets = append(f.forgets, id)
	if f.fail {
		return errors.New("hors ligne")
	}
	return nil
}

func (f *fakeSender) pingCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.pings)
}

type fixture struct {
	svc    *Service
	sender *fakeSender
	db     store.Store
	clock  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, err := sqlite.Open(context.Background(), config.DatabaseConfig{
		Path: ":memory:", BusyTimeout: 2 * time.Second, MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	f := &fixture{sender: &fakeSender{}, db: db, clock: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	f.svc = NewService(db.Telemetry(), f.sender, audit.NewAuditor(db.Audit(), zerolog.Nop()), zerolog.Nop())
	f.svc.now = func() time.Time { return f.clock }
	return f
}

// asAdmin est le contexte d'un administrateur connecté au dashboard.
func asAdmin() context.Context {
	return audit.WithAuditContext(context.Background(), "usr_admin", "203.0.113.7")
}

// actions rend les actions du journal d'audit, de la plus ancienne à la plus
// récente.
func (f *fixture) actions(t *testing.T) []*store.AuditEvent {
	t.Helper()
	events, err := f.db.Audit().List(context.Background(), 50, 0)
	require.NoError(t, err)
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events
}

func TestService_DisabledByDefault(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	st, err := f.svc.Status(ctx)
	require.NoError(t, err)
	assert.False(t, st.Enabled)
	assert.Equal(t, "https://telemetrie.exemple.org/v1/ping", st.Endpoint)
	assert.Equal(t, Message{Schema: 1, Version: version.Version, Arch: runtime.GOARCH}, st.Preview,
		"Réglages montre le message avant l'activation, sans identifiant encore")

	f.svc.SendIfDue(ctx)
	assert.Zero(t, f.sender.pingCount(), "rien ne part sans accord")
}

func TestService_EnableDrawsAnIDAndAudits(t *testing.T) {
	f := newFixture(t)

	st, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	assert.True(t, st.Enabled)
	assert.True(t, ValidInstallID(st.InstallID))
	assert.Equal(t, NewMessage(st.InstallID), st.Preview)

	again, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	assert.Equal(t, st.InstallID, again.InstallID, "déjà activée : l'identifiant ne change pas")

	events := f.actions(t)
	require.Len(t, events, 1, "une seule activation notée")
	assert.Equal(t, "telemetry.enable", events[0].Action)
	assert.Equal(t, "usr_admin", events[0].UserID)
}

func TestService_SendsOncePerDay(t *testing.T) {
	f := newFixture(t)
	st, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	ctx := context.Background()

	f.svc.SendIfDue(ctx)
	require.Equal(t, []Message{NewMessage(st.InstallID)}, f.sender.pings, "le message exact, rien d'autre")
	got, err := f.svc.Status(ctx)
	require.NoError(t, err)
	require.NotNil(t, got.LastSentAt)

	f.clock = f.clock.Add(23 * time.Hour)
	f.svc.SendIfDue(ctx)
	assert.Equal(t, 1, f.sender.pingCount(), "pas deux envois le même jour")

	f.clock = f.clock.Add(time.Hour)
	f.svc.SendIfDue(ctx)
	assert.Equal(t, 2, f.sender.pingCount(), "le lendemain, un nouvel envoi")
}

func TestService_FailureWaitsUntilTomorrow(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	ctx := context.Background()
	f.sender.fail = true

	f.svc.SendIfDue(ctx)
	f.clock = f.clock.Add(time.Hour)
	f.svc.SendIfDue(ctx)
	assert.Equal(t, 1, f.sender.pingCount(), "pas de nouvel essai avant le lendemain")
	got, err := f.svc.Status(ctx)
	require.NoError(t, err)
	assert.Nil(t, got.LastSentAt, "un échec n'est pas noté comme envoyé")

	f.sender.fail = false
	f.clock = f.clock.Add(23 * time.Hour)
	f.svc.SendIfDue(ctx)
	assert.Equal(t, 2, f.sender.pingCount())
}

func TestService_DisableErasesTheIDAndAsksTheCollectorToo(t *testing.T) {
	f := newFixture(t)
	st, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)

	forgotten, err := f.svc.Disable(asAdmin())
	require.NoError(t, err)
	assert.True(t, forgotten)
	assert.Equal(t, []string{st.InstallID}, f.sender.forgets)

	got, err := f.svc.Status(context.Background())
	require.NoError(t, err)
	assert.False(t, got.Enabled)
	assert.Empty(t, got.InstallID)
	f.svc.SendIfDue(context.Background())
	assert.Zero(t, f.sender.pingCount(), "plus aucun envoi, tout de suite")

	// Déjà désactivée : ni demande d'effacement, ni nouvelle entrée d'audit.
	forgotten, err = f.svc.Disable(asAdmin())
	require.NoError(t, err)
	assert.False(t, forgotten)
	assert.Len(t, f.sender.forgets, 1)

	events := f.actions(t)
	require.Len(t, events, 2)
	assert.Equal(t, "telemetry.disable", events[1].Action)
	assert.Equal(t, "usr_admin", events[1].UserID)

	// Réactiver tire un nouvel identifiant, sans lien avec l'ancien.
	again, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	assert.NotEqual(t, st.InstallID, again.InstallID)
}

func TestService_DisableHoldsEvenIfTheCollectorIsUnreachable(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	f.sender.fail = true

	forgotten, err := f.svc.Disable(asAdmin())
	require.NoError(t, err)
	assert.False(t, forgotten, "Réglages peut dire que la demande n'est pas arrivée")
	got, err := f.svc.Status(context.Background())
	require.NoError(t, err)
	assert.False(t, got.Enabled, "désactivée quand même")
}

func TestService_CommandLineIsAuditedAsServer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background() // aucun compte : la commande du serveur

	_, err := f.svc.Enable(ctx)
	require.NoError(t, err)
	_, err = f.svc.Disable(ctx)
	require.NoError(t, err)

	events := f.actions(t)
	require.Len(t, events, 2)
	for _, e := range events {
		assert.Empty(t, e.UserID)
		assert.JSONEq(t, `{"by":"server"}`, e.Metadata)
	}
}

func TestService_StartSendsThenStops(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Enable(asAdmin())
	require.NoError(t, err)
	f.svc.firstDelay = time.Millisecond

	errc := make(chan error, 1)
	go func() { errc <- f.svc.Start() }()
	require.Eventually(t, func() bool { return f.sender.pingCount() == 1 }, 2*time.Second, 5*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	require.NoError(t, f.svc.Shutdown(ctx))
	require.NoError(t, <-errc)
}

func TestService_ShutdownBeforeStart(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.svc.Shutdown(context.Background()))
	require.NoError(t, f.svc.Start(), "Start après Shutdown rend la main tout de suite")
}

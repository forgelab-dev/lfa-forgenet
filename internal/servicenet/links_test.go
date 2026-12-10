package servicenet_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// linkFixture : une base PostgreSQL « pg » et une application « boutique »
// (deux conteneurs web, un worker, et sa propre base « db » qui ne doit
// jamais rejoindre le réseau de pg).
type linkFixture struct {
	svc     *servicenet.Service
	network *fakeNetwork
	stacks  *fakeStacks
	links   store.ServiceLinkStore
	auditor *fakeAuditor
}

func newLinkFixture(t *testing.T) *linkFixture {
	t.Helper()
	f := &linkFixture{
		network: newFakeNetwork(),
		stacks: &fakeStacks{services: map[string][]compose.Service{
			"forgenet-pg": {{ID: "c-pg", Service: "postgres"}},
			"forgenet-boutique": {
				{ID: "c-web-1", Service: "web"}, {ID: "c-web-2", Service: "web"},
				{ID: "c-worker", Service: "worker"}, {ID: "c-db", Service: "db"},
			},
		}},
		links:   newLinkStore(t),
		auditor: &fakeAuditor{},
	}
	deps := &fakeDeployments{latest: map[string]*store.Deployment{
		"pg":       {ProjectID: "pg", TCPServices: pg},
		"boutique": {ProjectID: "boutique"},
	}}
	f.svc = servicenet.New(f.network, f.stacks, deps, f.links, f.auditor, zerolog.Nop())
	return f
}

func webToPG() servicenet.LinkRequest {
	return servicenet.LinkRequest{DatabaseProjectID: "pg", AppProjectID: "boutique", AppService: "web", CreatedBy: "user:usr_1"}
}

func (f *linkFixture) stored(t *testing.T) []*store.ServiceLink {
	t.Helper()
	list, err := f.links.ListServiceLinks(context.Background(), "")
	require.NoError(t, err)
	return list
}

func TestLink_ConnectsOnlyTheChosenService(t *testing.T) {
	f := newLinkFixture(t)

	l, addresses, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)

	assert.Equal(t, "pg", l.DatabaseProjectID)
	assert.Equal(t, "boutique", l.AppProjectID)
	assert.Equal(t, "web", l.AppService)
	assert.Equal(t, "user:usr_1", l.CreatedBy)
	assert.Equal(t, []string{"postgres.pg.forgenet.internal:5432"}, addresses)
	assert.ElementsMatch(t, []string{"c-pg@postgres.pg.forgenet.internal", "c-web-1@", "c-web-2@"},
		f.network.connected["forgenet-svc-pg"], "ni le worker ni la base de la boutique n'y entrent")
	assert.Equal(t, map[string]string{"forgenet.managed": "service"}, f.network.networks["forgenet-svc-pg"])
	assert.Len(t, f.stored(t), 1)
	assert.Equal(t, []string{"service.link service_link:true"}, f.auditor.events)
}

func TestLink_Refused(t *testing.T) {
	cases := map[string]struct {
		edit func(*servicenet.LinkRequest)
		want error
	}{
		"à elle-même":            {func(r *servicenet.LinkRequest) { r.AppProjectID = "pg" }, servicenet.ErrInvalid},
		"projet mal nommé":       {func(r *servicenet.LinkRequest) { r.AppProjectID = "Boutique!" }, servicenet.ErrInvalid},
		"service mal nommé":      {func(r *servicenet.LinkRequest) { r.AppService = "-web" }, servicenet.ErrInvalid},
		"pas une base":           {func(r *servicenet.LinkRequest) { r.DatabaseProjectID = "boutique"; r.AppProjectID = "pg" }, servicenet.ErrNotLinkable},
		"base inconnue":          {func(r *servicenet.LinkRequest) { r.DatabaseProjectID = "redis" }, servicenet.ErrNotLinkable},
		"service sans conteneur": {func(r *servicenet.LinkRequest) { r.AppService = "api" }, servicenet.ErrNotDeployed},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newLinkFixture(t)
			req := webToPG()
			tc.edit(&req)

			_, _, err := f.svc.Link(context.Background(), req)
			require.ErrorIs(t, err, tc.want)

			assert.Empty(t, f.stored(t), "rien n'est enregistré")
			for _, c := range f.network.connected["forgenet-svc-pg"] {
				assert.Contains(t, c, "c-pg@", "aucune application n'est branchée")
			}
			assert.Equal(t, []string{"service.link project:false"}, f.auditor.events, "l'échec est inscrit au journal")
		})
	}
}

func TestLink_TwiceIsAConflict(t *testing.T) {
	f := newLinkFixture(t)
	_, _, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)

	_, _, err = f.svc.Link(context.Background(), webToPG())
	assert.ErrorIs(t, err, store.ErrConflict)
	assert.Len(t, f.stored(t), 1)
}

func TestLink_DockerFailureLeavesNothingBehind(t *testing.T) {
	f := newLinkFixture(t)
	f.network.connectErr = map[string]error{"c-web-2": errors.New("docker en panne")}

	_, _, err := f.svc.Link(context.Background(), webToPG())
	require.Error(t, err)

	assert.Empty(t, f.stored(t), "la liaison est effacée")
	assert.Equal(t, []string{"c-pg@postgres.pg.forgenet.internal"}, f.network.connected["forgenet-svc-pg"],
		"le premier conteneur branché est débranché")
}

func TestUnlink(t *testing.T) {
	f := newLinkFixture(t)
	l, _, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)

	require.NoError(t, f.svc.Unlink(context.Background(), l.ID))

	assert.Empty(t, f.stored(t))
	assert.Equal(t, []string{"c-pg@postgres.pg.forgenet.internal"}, f.network.connected["forgenet-svc-pg"],
		"la base reste sur son réseau, l'application en sort")
	assert.Equal(t, []string{"service.link service_link:true", "service.unlink service_link:true"}, f.auditor.events)

	assert.ErrorIs(t, f.svc.Unlink(context.Background(), l.ID), store.ErrNotFound)
}

func TestUnlink_DockerRefusalChangesNothing(t *testing.T) {
	f := newLinkFixture(t)
	l, _, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)
	f.network.disconnectErr = errors.New("docker en panne")

	require.Error(t, f.svc.Unlink(context.Background(), l.ID))

	assert.Len(t, f.stored(t), 1, "la liaison reste")
	assert.Equal(t, "service.unlink service_link:false", f.auditor.events[len(f.auditor.events)-1])
}

func TestRelink_AfterTheAppIsRedeployed(t *testing.T) {
	f := newLinkFixture(t)
	_, _, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)

	// Le redéploiement recrée les conteneurs web.
	f.stacks.services["forgenet-boutique"] = []compose.Service{{ID: "c-web-3", Service: "web"}, {ID: "c-db", Service: "db"}}
	require.NoError(t, f.svc.Relink(context.Background(), "boutique"))

	assert.Contains(t, f.network.connected["forgenet-svc-pg"], "c-web-3@")
	assert.NotContains(t, f.network.connected["forgenet-svc-pg"], "c-db@")
	// Relink d'une base ne touche pas aux liaisons dont elle est la base.
	require.NoError(t, f.svc.Relink(context.Background(), "pg"))
}

func TestRemove_ForgetsTheLinksOfTheDeletedStack(t *testing.T) {
	for _, deleted := range []string{"pg", "boutique"} {
		t.Run(deleted, func(t *testing.T) {
			f := newLinkFixture(t)
			_, _, err := f.svc.Link(context.Background(), webToPG())
			require.NoError(t, err)

			require.NoError(t, f.svc.Remove(context.Background(), deleted))

			assert.Empty(t, f.stored(t), "la liaison est effacée, que la stack supprimée soit la base ou l'application")
			assert.Contains(t, f.auditor.events, "service.unlink service_link:true")
			assert.Equal(t, []string{"forgenet-svc-" + deleted}, f.network.removed)
		})
	}
}

func TestReconcile_ReconnectsLinkedApps(t *testing.T) {
	f := newLinkFixture(t)
	_, _, err := f.svc.Link(context.Background(), webToPG())
	require.NoError(t, err)
	// Après un redémarrage de l'hôte, les conteneurs ont changé.
	f.stacks.services["forgenet-boutique"] = []compose.Service{{ID: "c-web-9", Service: "web"}}
	f.network.connected = map[string][]string{}

	require.NoError(t, f.svc.Reconcile(context.Background()))
	assert.ElementsMatch(t, []string{"c-pg@postgres.pg.forgenet.internal", "c-web-9@"}, f.network.connected["forgenet-svc-pg"])

	// Application absente de l'hôte : la liaison est gardée pour son retour.
	delete(f.stacks.services, "forgenet-boutique")
	require.NoError(t, f.svc.Reconcile(context.Background()))
	assert.Len(t, f.stored(t), 1)
}

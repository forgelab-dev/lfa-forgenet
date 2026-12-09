package servicenet_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// fakeNetwork simule les réseaux de Docker.
type fakeNetwork struct {
	mu        sync.Mutex
	networks  map[string]map[string]string // nom -> étiquettes
	connected map[string][]string          // réseau -> conteneur@alias
	removed   []string
	ensureErr error
}

func newFakeNetwork() *fakeNetwork {
	return &fakeNetwork{networks: map[string]map[string]string{}, connected: map[string][]string{}}
}

func (f *fakeNetwork) EnsureInternalNetwork(_ context.Context, name string, labels map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ensureErr != nil {
		return f.ensureErr
	}
	f.networks[name] = labels
	return nil
}

func (f *fakeNetwork) ConnectToNetwork(_ context.Context, network, containerID string, aliases []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.networks[network]; !ok {
		return errors.New("réseau absent : " + network)
	}
	f.connected[network] = append(f.connected[network], containerID+"@"+strings.Join(aliases, ","))
	return nil
}

func (f *fakeNetwork) RemoveNetwork(_ context.Context, name string, _ map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, name)
	delete(f.networks, name)
	delete(f.connected, name)
	return nil
}

func (f *fakeNetwork) ListNetworks(_ context.Context, labels map[string]string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var names []string
	for name, have := range f.networks {
		if have["forgenet.managed"] == labels["forgenet.managed"] {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

// fakeStacks simule les stacks Compose de l'hôte.
type fakeStacks struct {
	services map[string][]compose.Service // stack -> conteneurs
}

func (f *fakeStacks) Services(_ context.Context, project string) ([]compose.Service, error) {
	return f.services[project], nil
}

func (f *fakeStacks) Projects(context.Context) ([]compose.Project, error) {
	var out []compose.Project
	for name, list := range f.services {
		out = append(out, compose.Project{Name: name, Containers: len(list)})
	}
	return out, nil
}

// fakeDeployments rend le dernier déploiement de chaque projet.
type fakeDeployments struct {
	latest map[string]*store.Deployment
}

func (f *fakeDeployments) ListDeployments(_ context.Context, projectID string, _, _ int) ([]*store.Deployment, error) {
	if d, ok := f.latest[projectID]; ok {
		return []*store.Deployment{d}, nil
	}
	return nil, nil
}

var pg = []store.TCPService{{Service: "postgres", Port: 5432}}

func newService(n *fakeNetwork, stacks *fakeStacks, deps *fakeDeployments) *servicenet.Service {
	return servicenet.New(n, stacks, deps, zerolog.Nop()).WithRetry(time.Millisecond)
}

func TestNames(t *testing.T) {
	assert.Equal(t, "forgenet-svc-base", servicenet.NetworkName("base"))
	assert.Equal(t, "postgres.base.forgenet.internal", servicenet.Alias("base", "postgres"))
}

func TestAttach_ConnectsOnlyTCPServices(t *testing.T) {
	n := newFakeNetwork()
	stacks := &fakeStacks{services: map[string][]compose.Service{
		"forgenet-base": {{ID: "c-pg", Service: "postgres"}, {ID: "c-admin", Service: "adminer"}},
	}}
	svc := newService(n, stacks, &fakeDeployments{})

	lines, err := svc.Attach(context.Background(), "base", pg)
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"forgenet.managed": "service"}, n.networks["forgenet-svc-base"])
	assert.Equal(t, []string{"c-pg@postgres.base.forgenet.internal"}, n.connected["forgenet-svc-base"],
		"le reste de la stack garde son propre réseau")
	assert.Equal(t, []string{"postgres joignable à postgres.base.forgenet.internal:5432"}, lines)
}

func TestAttach_ServiceWithoutContainer(t *testing.T) {
	n := newFakeNetwork()
	stacks := &fakeStacks{services: map[string][]compose.Service{"forgenet-base": {{ID: "c1", Service: "autre"}}}}
	_, err := newService(n, stacks, &fakeDeployments{}).Attach(context.Background(), "base", pg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "postgres")
}

func TestAttach_NetworkErrorIsReturned(t *testing.T) {
	n := newFakeNetwork()
	n.ensureErr = errors.New("réserve d'adresses épuisée")
	stacks := &fakeStacks{services: map[string][]compose.Service{"forgenet-base": {{ID: "c-pg", Service: "postgres"}}}}
	_, err := newService(n, stacks, &fakeDeployments{}).Attach(context.Background(), "base", pg)
	assert.ErrorIs(t, err, n.ensureErr)
}

func TestAttach_RejectsInvalidNames(t *testing.T) {
	svc := newService(newFakeNetwork(), &fakeStacks{}, &fakeDeployments{})
	_, err := svc.Attach(context.Background(), "Base!", pg)
	assert.ErrorIs(t, err, servicenet.ErrInvalid)
	_, err = svc.Attach(context.Background(), "base", []store.TCPService{{Service: "pg.sql", Port: 5432}})
	assert.ErrorIs(t, err, servicenet.ErrInvalid)
}

func TestRemove(t *testing.T) {
	n := newFakeNetwork()
	n.networks["forgenet-svc-base"] = map[string]string{"forgenet.managed": "service"}
	require.NoError(t, newService(n, &fakeStacks{}, &fakeDeployments{}).Remove(context.Background(), "base"))
	assert.Equal(t, []string{"forgenet-svc-base"}, n.removed)
}

func TestReconcile(t *testing.T) {
	n := newFakeNetwork()
	// Réseau d'une base dont la stack a disparu, et réseau d'un autre outil.
	n.networks["forgenet-svc-ancienne"] = map[string]string{"forgenet.managed": "service"}
	n.networks["forgenet-edge"] = map[string]string{"forgenet.managed": "edge"}
	stacks := &fakeStacks{services: map[string][]compose.Service{
		"forgenet-base": {{ID: "c-pg", Service: "postgres"}},
		"forgenet-site": {{ID: "c-web", Service: "web"}},
		"autre-projet":  {{ID: "c-x", Service: "x"}},
	}}
	deps := &fakeDeployments{latest: map[string]*store.Deployment{
		"base": {ProjectID: "base", TCPServices: pg},
		"site": {ProjectID: "site"}, // fichier Compose déployé à la main
	}}

	require.NoError(t, newService(n, stacks, deps).Reconcile(context.Background()))

	assert.Equal(t, []string{"c-pg@postgres.base.forgenet.internal"}, n.connected["forgenet-svc-base"])
	assert.NotContains(t, n.networks, "forgenet-svc-site", "aucun réseau pour une application sans service tcp")
	assert.Equal(t, []string{"forgenet-svc-ancienne"}, n.removed, "seul le réseau orphelin est retiré")
	assert.Contains(t, n.networks, "forgenet-edge")
}

func TestStartRetriesThenShutdown(t *testing.T) {
	n := newFakeNetwork()
	n.ensureErr = errors.New("démon injoignable")
	stacks := &fakeStacks{services: map[string][]compose.Service{"forgenet-base": {{ID: "c-pg", Service: "postgres"}}}}
	deps := &fakeDeployments{latest: map[string]*store.Deployment{"base": {ProjectID: "base", TCPServices: pg}}}
	svc := newService(n, stacks, deps)

	done := make(chan error, 1)
	go func() { done <- svc.Start() }()
	time.Sleep(20 * time.Millisecond)
	n.mu.Lock()
	n.ensureErr = nil
	n.mu.Unlock()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Start n'a pas fini après le retour du démon")
	}
	n.mu.Lock()
	assert.Equal(t, []string{"c-pg@postgres.base.forgenet.internal"}, n.connected["forgenet-svc-base"])
	n.mu.Unlock()
	require.NoError(t, svc.Shutdown(context.Background()))
}

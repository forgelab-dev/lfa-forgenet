package docker_test

import (
	"context"
	"errors"
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
)

// pauseClient répond à la liste et à la pause des conteneurs.
type pauseClient struct {
	docker.EngineClient // méthodes non utilisées : panique si appelées

	listOpts   client.ContainerListOptions
	items      []container.Summary
	inspect    container.InspectResponse
	inspectErr error
	unpauseErr error
	unpaused   []string
}

func (p *pauseClient) ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error) {
	return client.ContainerInspectResult{Container: p.inspect}, p.inspectErr
}

func (p *pauseClient) ContainerList(_ context.Context, opts client.ContainerListOptions) (client.ContainerListResult, error) {
	p.listOpts = opts
	return client.ContainerListResult{Items: p.items}, nil
}

func (p *pauseClient) ContainerUnpause(_ context.Context, id string, _ client.ContainerUnpauseOptions) (client.ContainerUnpauseResult, error) {
	p.unpaused = append(p.unpaused, id)
	return client.ContainerUnpauseResult{}, p.unpauseErr
}

func paused(on bool) container.InspectResponse {
	return container.InspectResponse{State: &container.State{Paused: on, Running: true}}
}

func TestStackContainers_DependancesDeCompose(t *testing.T) {
	cli := &pauseClient{items: []container.Summary{
		{ID: "c-app", State: container.StateRunning, Labels: map[string]string{
			"com.docker.compose.service":    "app",
			"com.docker.compose.depends_on": "cache:service_started:false,db:service_healthy:true",
		}},
		{ID: "c-db", State: container.StatePaused, Labels: map[string]string{"com.docker.compose.service": "db"}},
	}}
	engine, err := docker.NewWithClient(cli, "127.0.0.1")
	require.NoError(t, err)

	got, err := engine.StackContainers(context.Background(), "forgenet-boutique")
	require.NoError(t, err)
	assert.Equal(t, []orchestrator.StackContainer{
		{ID: "c-app", Service: "app", DependsOn: []string{"cache", "db"}, State: orchestrator.StateRunning},
		{ID: "c-db", Service: "db", State: orchestrator.StatePaused},
	}, got)
	assert.True(t, cli.listOpts.All, "les conteneurs arrêtés sont listés aussi")
	assert.Equal(t, client.Filters{"label": {"com.docker.compose.project=forgenet-boutique": true}}, cli.listOpts.Filters)

	_, err = engine.StackContainers(context.Background(), " ")
	require.ErrorIs(t, err, orchestrator.ErrInvalidArgument)
}

func TestUnpause(t *testing.T) {
	cli := &pauseClient{inspect: paused(true)}
	engine, err := docker.NewWithClient(cli, "127.0.0.1")
	require.NoError(t, err)
	require.NoError(t, engine.Unpause(context.Background(), "c1"))
	assert.Equal(t, []string{"c1"}, cli.unpaused)
}

func TestUnpause_RienALiberer(t *testing.T) {
	cases := map[string]*pauseClient{
		"conteneur pas figé":                         {inspect: paused(false)},
		"conteneur disparu":                          {inspectErr: cerrdefs.ErrNotFound},
		"conteneur disparu entre lecture et reprise": {inspect: paused(true), unpauseErr: cerrdefs.ErrNotFound},
	}
	for name, cli := range cases {
		t.Run(name, func(t *testing.T) {
			engine, err := docker.NewWithClient(cli, "127.0.0.1")
			require.NoError(t, err)
			require.NoError(t, engine.Unpause(context.Background(), "c1"))
		})
	}
	assert.Empty(t, cases["conteneur pas figé"].unpaused, "aucune reprise demandée")
}

func TestUnpause_PanneRemontee(t *testing.T) {
	for name, cli := range map[string]*pauseClient{
		"lecture": {inspectErr: errors.New("démon injoignable")},
		"reprise": {inspect: paused(true), unpauseErr: errors.New("démon injoignable")},
	} {
		t.Run(name, func(t *testing.T) {
			engine, err := docker.NewWithClient(cli, "127.0.0.1")
			require.NoError(t, err)
			require.Error(t, engine.Unpause(context.Background(), "c1"))
		})
	}
	engine, err := docker.NewWithClient(&pauseClient{}, "127.0.0.1")
	require.NoError(t, err)
	require.ErrorIs(t, engine.Unpause(context.Background(), ""), orchestrator.ErrInvalidArgument)
}

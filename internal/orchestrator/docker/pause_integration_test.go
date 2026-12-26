package docker_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
)

// TestPause_RealDocker fige et libère un conteneur étiqueté comme ceux de
// Compose, puis vérifie que libérer un conteneur qui n'est plus figé, ou qui a
// disparu, ne fait rien. Sauté avec -short ou sans démon Docker.
func TestPause_RealDocker(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	engine, err := docker.New(config.DockerConfig{PublishHost: "127.0.0.1"})
	require.NoError(t, err)
	defer func() { _ = engine.Close() }()
	if err := engine.Ping(ctx); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}
	ensureImage(ctx, t)

	stack := ids.New("forgenet-it-pause")
	c, err := engine.Create(ctx, orchestrator.CreateSpec{
		Name:  ids.New("forgenet-test"),
		Image: integrationImage,
		Labels: map[string]string{
			"com.docker.compose.project":    stack,
			"com.docker.compose.service":    "web",
			"com.docker.compose.depends_on": "db:service_started:false",
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = engine.Remove(context.Background(), c.ID, true) })
	_, err = engine.Start(ctx, c.ID)
	require.NoError(t, err)

	got, err := engine.StackContainers(ctx, stack)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, orchestrator.StackContainer{ID: c.ID, Service: "web", DependsOn: []string{"db"}, State: orchestrator.StateRunning}, got[0])

	require.NoError(t, engine.Pause(ctx, c.ID))
	state, err := engine.Get(ctx, c.ID)
	require.NoError(t, err)
	assert.Equal(t, orchestrator.StatePaused, state.State)

	require.NoError(t, engine.Unpause(ctx, c.ID))
	state, err = engine.Get(ctx, c.ID)
	require.NoError(t, err)
	assert.Equal(t, orchestrator.StateRunning, state.State)

	require.NoError(t, engine.Unpause(ctx, c.ID), "un conteneur qui n'est plus figé")
	require.NoError(t, engine.Remove(ctx, c.ID, true))
	require.NoError(t, engine.Unpause(ctx, c.ID), "un conteneur disparu")
}

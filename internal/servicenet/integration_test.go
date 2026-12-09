package servicenet_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// Une « base » (nginx répond sur 80) et un service voisin qui ne doit pas
// rejoindre le réseau des services.
const baseStack = `services:
  db:
    image: nginx:alpine
  admin:
    image: nginx:alpine
`

// TestService_RealDocker installe une stack, la branche sur son réseau des
// services, vérifie qu'une autre application la joint par son alias et ne
// voit pas le reste de la stack, puis retire le réseau. Sauté avec -short ou
// sans démon Docker.
func TestService_RealDocker(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}

	engine, err := docker.New(config.DockerConfig{PublishHost: "127.0.0.1"})
	require.NoError(t, err)
	defer func() { _ = engine.Close() }()
	stacks, err := compose.New(config.DockerConfig{PublishHost: "127.0.0.1"})
	require.NoError(t, err)

	project := "it-" + strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_"))
	stack := deploy.StackName(project)
	client := "fn-client-" + project
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = exec.CommandContext(ctx, "docker", "rm", "-f", client).Run()
		_ = stacks.Remove(ctx, stack, true)
		_ = exec.CommandContext(ctx, "docker", "network", "rm", servicenet.NetworkName(project)).Run()
	})
	require.NoError(t, stacks.Deploy(ctx, stack, []byte(baseStack), nil, nil))

	svc := servicenet.New(engine, stacks, &fakeDeployments{}, zerolog.Nop())
	lines, err := svc.Attach(ctx, project, []store.TCPService{{Service: "db", Port: 80}})
	require.NoError(t, err)
	alias := servicenet.Alias(project, "db")
	assert.Equal(t, []string{"db joignable à " + alias + ":80"}, lines)
	_, err = svc.Attach(ctx, project, []store.TCPService{{Service: "db", Port: 80}})
	require.NoError(t, err, "un second branchement ne change rien")

	// Une application branchée sur le réseau joint la base par son alias…
	net := servicenet.NetworkName(project)
	out, err := exec.CommandContext(ctx, "docker", "run", "--rm", "--name", client, "--network", net,
		"nginx:alpine", "wget", "-qO-", "-T", "5", "http://"+alias).CombinedOutput()
	require.NoError(t, err, "%s", out)
	assert.Contains(t, string(out), "nginx")
	// …mais pas le service voisin, resté sur le réseau de sa stack.
	out, err = exec.CommandContext(ctx, "docker", "run", "--rm", "--network", net,
		"nginx:alpine", "wget", "-qO-", "-T", "5", "http://"+servicenet.Alias(project, "admin")).CombinedOutput()
	assert.Error(t, err, "le service admin ne doit pas être joignable : %s", out)

	require.NoError(t, svc.Remove(ctx, project))
	out, _ = exec.CommandContext(ctx, "docker", "network", "inspect", net).CombinedOutput()
	assert.Contains(t, strings.ToLower(string(out)), "not found")
}

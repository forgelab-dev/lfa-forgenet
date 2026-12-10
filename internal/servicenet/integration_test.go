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

	svc := servicenet.New(engine, stacks, &fakeDeployments{}, newLinkStore(t), nil, zerolog.Nop())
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

// appStack est une application dont seul le service web sera relié à la base.
const appStack = `services:
  web:
    image: nginx:alpine
  worker:
    image: nginx:alpine
`

// TestLink_RealDocker relie le service web d'une application à une base, vérifie
// que lui seul la joint par son alias, puis délie. Sauté avec -short ou sans
// démon Docker.
func TestLink_RealDocker(t *testing.T) {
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

	suffix := strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_"))
	base, app := "itb-"+suffix, "ita-"+suffix
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = stacks.Remove(ctx, deploy.StackName(app), true)
		_ = stacks.Remove(ctx, deploy.StackName(base), true)
		_ = exec.CommandContext(ctx, "docker", "network", "rm", servicenet.NetworkName(base)).Run()
	})
	require.NoError(t, stacks.Deploy(ctx, deploy.StackName(base), []byte(baseStack), nil, nil))
	require.NoError(t, stacks.Deploy(ctx, deploy.StackName(app), []byte(appStack), nil, nil))

	deps := &fakeDeployments{latest: map[string]*store.Deployment{
		base: {ProjectID: base, TCPServices: []store.TCPService{{Service: "db", Port: 80}}},
	}}
	svc := servicenet.New(engine, stacks, deps, newLinkStore(t), nil, zerolog.Nop())

	containerOf := func(service string) string {
		list, err := stacks.Services(ctx, deploy.StackName(app))
		require.NoError(t, err)
		for _, c := range list {
			if c.Service == service {
				return c.ID
			}
		}
		t.Fatalf("service %s introuvable", service)
		return ""
	}
	reach := func(service string) error {
		return exec.CommandContext(ctx, "docker", "exec", containerOf(service),
			"wget", "-qO-", "-T", "5", "http://"+servicenet.Alias(base, "db")).Run()
	}

	require.Error(t, reach("web"), "sans liaison, l'application ne voit pas la base")

	l, addresses, err := svc.Link(ctx, servicenet.LinkRequest{DatabaseProjectID: base, AppProjectID: app, AppService: "web", CreatedBy: "user:test"})
	require.NoError(t, err)
	assert.Equal(t, []string{servicenet.Alias(base, "db") + ":80"}, addresses)
	require.NoError(t, reach("web"), "le service relié joint la base par son alias")
	assert.Error(t, reach("worker"), "le reste de l'application n'est pas relié")

	require.NoError(t, svc.Unlink(ctx, l.ID))
	assert.Error(t, reach("web"), "délié, le service ne voit plus la base")
}

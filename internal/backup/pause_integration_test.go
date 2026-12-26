package backup_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/backup"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
)

// Variables qui transforment le binaire de test en « ForgeNet » qui fige une
// application puis attend d'être tué.
const (
	helperEnv   = "FORGENET_TEST_FREEZE_HELPER"
	helperDB    = "FORGENET_TEST_FREEZE_DB"
	helperStack = "FORGENET_TEST_FREEZE_PROJECT"
	helperReady = "FIGEE"
)

// Une base et une application qui en dépend.
const pauseStack = `services:
  db:
    image: nginx:alpine
  web:
    image: nginx:alpine
    depends_on: [db]
`

func openStore(t *testing.T, path string) store.Store {
	t.Helper()
	st, err := sqlite.Open(context.Background(), config.DatabaseConfig{
		Path: path, BusyTimeout: 2 * time.Second, MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	return st
}

// TestFreezeHelper n'est pas un test : c'est le ForgeNet tué par
// TestFreeze_RealDocker_ArretBrutal. Il fige l'application, le dit, puis
// attend sans jamais la reprendre.
func TestFreezeHelper(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		t.Skip("processus d'aide de TestFreeze_RealDocker_ArretBrutal")
	}
	engine, err := docker.New(config.DockerConfig{PublishHost: "127.0.0.1"})
	require.NoError(t, err)
	st := openStore(t, os.Getenv(helperDB))
	_, err = backup.NewFreezer(engine, st.Backups(), zerolog.Nop()).Freeze(context.Background(), os.Getenv(helperStack))
	require.NoError(t, err)
	_, _ = os.Stdout.WriteString(helperReady + "\n")
	select {}
}

// TestFreeze_RealDocker_ArretBrutal fige une vraie stack depuis un processus
// tué par SIGKILL pendant la pause, puis vérifie qu'un nouveau ForgeNet, sur
// la même base, la libère à son démarrage. Sauté avec -short ou sans Docker.
func TestFreeze_RealDocker_ArretBrutal(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}

	project := "it-" + strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_"))
	stack := deploy.StackName(project)
	dir := t.TempDir()
	composeFile := filepath.Join(dir, "compose.yml")
	require.NoError(t, os.WriteFile(composeFile, []byte(pauseStack), 0o600))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = exec.CommandContext(ctx, "docker", "compose", "-p", stack, "-f", composeFile, "down", "--timeout", "1").Run()
	})
	out, err := exec.CommandContext(ctx, "docker", "compose", "-p", stack, "-f", composeFile, "up", "--detach", "--wait").CombinedOutput()
	require.NoError(t, err, "%s", out)

	// Le premier ForgeNet fige l'application, puis il est tué net.
	dbPath := filepath.Join(dir, "forgenet.db")
	helper := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFreezeHelper$", "-test.count=1") //nolint:gosec // le binaire de test lui-même
	helper.Env = append(os.Environ(), helperEnv+"=1", helperDB+"="+dbPath, helperStack+"="+project)
	stdout, err := helper.StdoutPipe()
	require.NoError(t, err)
	helper.Stderr = os.Stderr
	require.NoError(t, helper.Start())
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if scanner.Text() == helperReady {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		require.True(t, ok, "le processus d'aide s'est arrêté avant de figer l'application")
	case <-time.After(time.Minute):
		t.Fatal("le processus d'aide n'a pas figé l'application")
	}
	require.NoError(t, helper.Process.Kill())
	_ = helper.Wait()

	engine, err := docker.New(config.DockerConfig{PublishHost: "127.0.0.1"})
	require.NoError(t, err)
	defer func() { _ = engine.Close() }()
	paused := func() int {
		containers, err := engine.StackContainers(ctx, stack)
		require.NoError(t, err)
		n := 0
		for _, c := range containers {
			if c.State == "paused" {
				n++
			}
		}
		return n
	}
	require.Equal(t, 2, paused(), "ForgeNet tué pendant la pause : l'application est restée figée")

	// Le ForgeNet suivant démarre sur la même base et la libère.
	st := openStore(t, dbPath)
	defer func() { _ = st.Close() }()
	pending, err := st.Backups().ListAppPauses(ctx)
	require.NoError(t, err)
	require.Len(t, pending, 1, "la pause était notée avant de figer")
	freezer := backup.NewFreezer(engine, st.Backups(), zerolog.Nop())
	go func() { _ = freezer.Start() }()
	defer func() { _ = freezer.Shutdown(context.Background()) }()

	assert.Eventually(t, func() bool { return paused() == 0 }, 30*time.Second, 100*time.Millisecond,
		"l'application repart au démarrage")
	assert.Eventually(t, func() bool {
		pending, err := st.Backups().ListAppPauses(ctx)
		return err == nil && len(pending) == 0
	}, 30*time.Second, 100*time.Millisecond, "la note est effacée")

	// Et l'application répond de nouveau.
	out, err = exec.CommandContext(ctx, "docker", "compose", "-p", stack, "-f", composeFile,
		"exec", "-T", "web", "wget", "-qO-", "-T", "5", "http://db").CombinedOutput()
	require.NoError(t, err, "%s", out)
	assert.Contains(t, string(out), "nginx")
}

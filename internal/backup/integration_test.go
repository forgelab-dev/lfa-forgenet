package backup_test

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/backup"
	"github.com/forgelab-dev/lfa-forgenet/internal/ids"
)

// resticImage lit dans deploy/Dockerfile l'image d'où vient restic : le test
// essaie le binaire exact que reçoit l'image de ForgeNet.
func resticImage(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "deploy", "Dockerfile"))
	require.NoError(t, err)
	m := regexp.MustCompile(`(?m)^FROM (restic/restic:\S+) AS restic$`).FindSubmatch(b)
	require.NotNil(t, m, "étape restic introuvable dans deploy/Dockerfile")
	return string(m[1])
}

// dockerCLI lance la commande docker et rend sa sortie ; échoue le test sinon.
func dockerCLI(ctx context.Context, t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	require.NoError(t, err, "docker %v : %s", args, out)
	return string(out)
}

// inspected est la partie de `docker inspect` qui dit ce que le conteneur
// peut faire.
type inspected struct {
	State      struct{ Running bool }
	Config     struct{ Env []string }
	HostConfig struct {
		NetworkMode    string
		CapAdd         []string
		CapDrop        []string
		Privileged     bool
		ReadonlyRootfs bool
		SecurityOpt    []string
	}
	Mounts []struct {
		Type        string
		Name        string
		Source      string
		Destination string
		RW          bool
	}
}

// TestRun_RealDocker sauvegarde un vrai volume avec le restic de l'image, et
// vérifie pendant que le conteneur tourne qu'il n'a ni réseau, ni socket, ni
// capacité en trop, et que la clé n'apparaît nulle part dans `docker
// inspect`. Sauté avec -short ou sans démon Docker.
func TestRun_RealDocker(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}
	image := resticImage(t)
	dockerCLI(ctx, t, "pull", "--quiet", image)

	suffix := strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_"))
	volume := "fn-it-backup-" + suffix
	name := "fn-it-restic-" + suffix
	// Dépôt et dossier de travail sont créés par Docker, à root, comme en
	// production : le conteneur n'a pas le droit d'écrire ailleurs.
	parent := t.TempDir()
	repo, work := filepath.Join(parent, "depot"), filepath.Join(parent, "travail")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = exec.CommandContext(ctx, "docker", "rm", "--force", name).Run()
		_ = exec.CommandContext(ctx, "docker", "volume", "rm", "--force", volume).Run()
		// Les fichiers sont à root : un conteneur les retire avant TempDir.
		_ = exec.CommandContext(ctx, "docker", "run", "--rm", "--user", "0:0", "--volume", parent+":/p",
			"--entrypoint", "sh", image, "-c", "rm -rf /p/depot /p/travail").Run()
	})

	// Un fichier lisible par son seul propriétaire, qui n'est pas root : le
	// conteneur le lit grâce à DAC_READ_SEARCH, sans autre droit.
	dockerCLI(ctx, t, "volume", "create", volume)
	dockerCLI(ctx, t, "run", "--rm", "--user", "0:0", "--volume", volume+":/d", "--entrypoint", "sh", image,
		"-c", "printf donnee-privee > /d/secret && chown 999:999 /d/secret && chmod 600 /d/secret")

	const key = "cle-d-essai-qui-ne-doit-pas-fuir"
	job := backup.Job{Name: name, Image: image, Repository: repo, Work: work, Seccomp: seccompFile(t)}
	d := backup.CLI{}

	// init attend la clé sur l'entrée standard : le conteneur tourne, on
	// l'inspecte avant de la donner.
	job.Args = []string{"init"}
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	go func() {
		_, err := d.Run(ctx, pr, mustArgs(t, job)...)
		done <- err
	}()
	info := waitRunning(ctx, t, name)
	// La clé est écrite après cette lecture : seule compte ici l'absence de
	// RESTIC_PASSWORD. Elle est cherchée dans la sortie brute plus bas.
	assertNoKey(t, info, "", key)
	_, err := pw.Write([]byte(key + "\n"))
	require.NoError(t, err)
	require.NoError(t, pw.Close())
	require.NoError(t, <-done)

	assert.Equal(t, "none", info.HostConfig.NetworkMode, "aucun réseau")
	assert.Equal(t, []string{"ALL"}, info.HostConfig.CapDrop)
	assert.Equal(t, []string{"CAP_DAC_READ_SEARCH"}, normalizeCaps(info.HostConfig.CapAdd), "aucune capacité sauf la lecture")
	assert.False(t, info.HostConfig.Privileged)
	assert.True(t, info.HostConfig.ReadonlyRootfs)
	assert.Contains(t, info.HostConfig.SecurityOpt, "no-new-privileges")
	assertSeccomp(t, info.HostConfig.SecurityOpt)
	for _, m := range info.Mounts {
		assert.NotContains(t, m.Source, "docker.sock", "jamais le socket Docker")
		assert.NotContains(t, m.Destination, "docker.sock", "jamais le socket Docker")
	}

	// La sauvegarde du volume, monté en lecture seule.
	job.Args = []string{"backup", "--host", "forgenet", backup.SourcesMount}
	job.Volumes = []string{volume}
	go func() {
		_, err := backup.Run(ctx, d, job, []byte(key))
		done <- err
	}()
	// Le conteneur peut finir avant d'être vu : seul le montage compte ici.
	// La clé est déjà donnée : elle ne doit pas apparaître pour autant.
	sawRunning := false
	if info, raw, ok := tryRunning(ctx, name); ok {
		sawRunning = true
		for _, m := range info.Mounts {
			if m.Type == "volume" {
				assert.False(t, m.RW, "le volume %s est en lecture seule", m.Name)
			}
		}
		assertNoKey(t, info, raw, key)
	}
	require.NoError(t, <-done)
	t.Logf("conteneur de sauvegarde inspecté en marche : %v", sawRunning)

	// Le fichier privé est bien dans la sauvegarde, et le dépôt est sain.
	job.Volumes = nil
	job.Args = []string{"--quiet", "dump", "latest", filepath.Join(backup.SourcesMount, volume, "secret")}
	out, err := backup.Run(ctx, d, job, []byte(key))
	require.NoError(t, err)
	assert.Equal(t, "donnee-privee", out)
	job.Args = []string{"check"}
	_, err = backup.Run(ctx, d, job, []byte(key))
	require.NoError(t, err)

	// Une mauvaise clé n'ouvre rien.
	job.Args = []string{"snapshots"}
	_, err = backup.Run(ctx, d, job, []byte("mauvaise-cle"))
	require.Error(t, err)

}

// TestRun_RealDocker_VolumeIntrouvable : rien n'est lancé, et Docker n'a pas
// créé de volume vide à la place.
func TestRun_RealDocker_VolumeIntrouvable(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}
	volume := "fn-it-absent-" + strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_"))
	job := backup.Job{
		Name: "fn-it-absent", Image: resticImage(t),
		Repository: "/nexiste/pas/depot", Work: "/nexiste/pas/travail",
		Volumes: []string{volume}, Args: []string{"backup", backup.SourcesMount},
	}
	_, err := backup.Run(ctx, backup.CLI{}, job, []byte("cle"))
	require.ErrorIs(t, err, backup.ErrVolumeMissing)
	err = exec.CommandContext(ctx, "docker", "volume", "inspect", volume).Run()
	assert.Error(t, err, "aucun volume créé")
}

// TestRun_RealDocker_OpenByHandleAtRefuse lance, avec les droits exacts du
// conteneur jetable, un programme qui essaie open_by_handle_at sur le dossier
// du dépôt : notre profil seccomp le refuse. Contre-épreuve : sans ce profil,
// Docker le permet à un conteneur qui a DAC_READ_SEARCH.
func TestRun_RealDocker_OpenByHandleAtRefuse(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration Docker sauté avec -short")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("démon Docker indisponible : %v", err)
	}
	image := resticImage(t)
	dockerCLI(ctx, t, "pull", "--quiet", image)

	// Statique, pour tourner dans l'image de restic.
	helper := filepath.Join(t.TempDir(), "handleat")
	build := exec.CommandContext(ctx, "go", "build", "-o", helper, "./testdata/handleat")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := build.CombinedOutput()
	require.NoError(t, err, "compilation du programme d'essai : %s", out)

	parent := t.TempDir()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = exec.CommandContext(ctx, "docker", "run", "--rm", "--user", "0:0", "--volume", parent+":/p",
			"--entrypoint", "sh", image, "-c", "rm -rf /p/depot /p/travail").Run()
	})
	job := backup.Job{
		Name:  "fn-it-handle-" + strings.ToLower(strings.TrimPrefix(ids.New("t"), "t_")),
		Image: image, Repository: filepath.Join(parent, "depot"), Work: filepath.Join(parent, "travail"),
		Args: []string{"snapshots"}, Seccomp: seccompFile(t),
	}

	run := func(args []string) string {
		cmd := exec.CommandContext(ctx, "docker", args...)
		out, _ := cmd.CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	args := withHelper(t, mustArgs(t, job), helper, image)
	assert.Equal(t, "refusé", run(args), "open_by_handle_at doit être refusé dans le conteneur jetable")

	var withoutProfile []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--security-opt" && strings.HasPrefix(args[i+1], "seccomp=") {
			i++
			continue
		}
		withoutProfile = append(withoutProfile, args[i])
	}
	// Seulement notée : si Docker refusait un jour l'appel par défaut, notre
	// profil resterait juste.
	t.Logf("contre-épreuve, avec le profil par défaut de Docker : open_by_handle_at %s", run(withoutProfile))
}

// withHelper remplace restic par le programme d'essai, monté en lecture seule.
func withHelper(t *testing.T, args []string, helper, image string) []string {
	t.Helper()
	var out []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--entrypoint":
			out = append(out, "--entrypoint", "/essai")
			i++
		case image:
			out = append(out, "--volume", helper+":/essai:ro", image)
		default:
			out = append(out, args[i])
		}
	}
	require.Contains(t, out, "/essai")
	return out
}

// seccompFile écrit le profil du conteneur jetable pour la CLI docker.
func seccompFile(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "seccomp.json")
	require.NoError(t, os.WriteFile(file, backup.SeccompProfile(), 0o600))
	return file
}

// assertSeccomp vérifie que le conteneur tourne avec notre profil : Docker
// garde dans SecurityOpt le contenu du profil reçu.
func assertSeccomp(t *testing.T, opts []string) {
	t.Helper()
	for _, o := range opts {
		if profile, ok := strings.CutPrefix(o, "seccomp="); ok {
			assert.NotContains(t, profile, "open_by_handle_at", "le profil appliqué ne permet pas open_by_handle_at")
			assert.Contains(t, profile, "SCMP_ACT_ERRNO")
			return
		}
	}
	t.Errorf("aucun profil seccomp dans SecurityOpt : %v", opts)
}

func mustArgs(t *testing.T, j backup.Job) []string {
	t.Helper()
	args, err := j.DockerArgs()
	require.NoError(t, err)
	return args
}

// tryRunning renvoie le conteneur décodé et la sortie brute de `docker
// inspect`, dès qu'il tourne.
func tryRunning(ctx context.Context, name string) (inspected, string, bool) {
	for range 100 {
		out, err := exec.CommandContext(ctx, "docker", "inspect", name).Output()
		if err == nil {
			var infos []inspected
			if json.Unmarshal(out, &infos) == nil && len(infos) == 1 && infos[0].State.Running {
				return infos[0], string(out), true
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return inspected{}, "", false
}

func waitRunning(ctx context.Context, t *testing.T, name string) inspected {
	t.Helper()
	info, _, ok := tryRunning(ctx, name)
	require.True(t, ok, "le conteneur %s n'a pas démarré", name)
	return info
}

// assertNoKey cherche la clé dans tout ce que `docker inspect` montre.
func assertNoKey(t *testing.T, info inspected, raw, key string) {
	t.Helper()
	assert.NotContains(t, raw, key)
	for _, e := range info.Config.Env {
		assert.False(t, strings.HasPrefix(e, "RESTIC_PASSWORD"), "aucune clé dans l'environnement : %s", e)
	}
}

func normalizeCaps(caps []string) []string {
	out := make([]string, len(caps))
	for i, c := range caps {
		if !strings.HasPrefix(c, "CAP_") {
			c = "CAP_" + c
		}
		out[i] = c
	}
	return out
}

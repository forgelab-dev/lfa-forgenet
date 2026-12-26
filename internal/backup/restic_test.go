package backup_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/backup"
)

// fakeDocker note chaque appel et ce qu'il a reçu sur l'entrée standard.
type fakeDocker struct {
	calls  [][]string
	stdins []string
	// fail fait échouer les appels dont le premier argument correspond.
	fail map[string]error
	// onRun est appelé pendant « docker run », pour simuler une annulation.
	onRun func()
}

func (f *fakeDocker) Run(_ context.Context, stdin io.Reader, args ...string) (string, error) {
	f.calls = append(f.calls, args)
	in := ""
	if stdin != nil {
		b, _ := io.ReadAll(stdin)
		in = string(b)
	}
	f.stdins = append(f.stdins, in)
	if args[0] == "run" && f.onRun != nil {
		f.onRun()
	}
	if err, ok := f.fail[args[0]]; ok {
		return "", err
	}
	return "ok", nil
}

func validJob() backup.Job {
	return backup.Job{
		Name:       "forgenet-backup-app1",
		Image:      "ghcr.io/forgelab-dev/forgenet-server:0.18.0",
		Repository: "/opt/forgenet/sauvegardes-applications",
		Work:       "/opt/forgenet/sauvegardes-travail",
		Volumes:    []string{"forgenet-app1_data", "forgenet-app1_db"},
		Args:       []string{"backup", "/sources"},
		Seccomp:    "/tmp/forgenet-seccomp-test.json",
	}
}

func TestDockerArgs_ConteneurSansDroitsEnTrop(t *testing.T) {
	args, err := validJob().DockerArgs()
	require.NoError(t, err)

	assert.Equal(t, []string{
		"run", "--interactive", "--rm", "--name", "forgenet-backup-app1",
		"--label", "forgenet.system=true",
		"--user", "0:0",
		"--cap-drop", "ALL",
		"--cap-add", "DAC_READ_SEARCH",
		"--security-opt", "no-new-privileges",
		"--security-opt", "seccomp=/tmp/forgenet-seccomp-test.json",
		"--network", "none",
		"--read-only",
		"--entrypoint", "/usr/bin/restic",
		"--env", "GOMAXPROCS=2",
		"--env", "TMPDIR=/travail",
		"--env", "RESTIC_CACHE_DIR=/travail/cache",
		"--volume", "/opt/forgenet/sauvegardes-applications:/depot",
		"--volume", "/opt/forgenet/sauvegardes-travail:/travail",
		"--mount", "type=volume,source=forgenet-app1_data,target=/sources/forgenet-app1_data,readonly",
		"--mount", "type=volume,source=forgenet-app1_db,target=/sources/forgenet-app1_db,readonly",
		"ghcr.io/forgelab-dev/forgenet-server:0.18.0",
		"--repo", "/depot", "backup", "/sources",
	}, args)

	joined := strings.Join(args, " ")
	assert.NotContains(t, joined, "docker.sock", "jamais le socket Docker")
	assert.NotContains(t, joined, "--privileged")
	assert.NotContains(t, joined, "RESTIC_PASSWORD", "la clé ne passe jamais par l'environnement")
}

func TestDockerArgs_Refus(t *testing.T) {
	cases := map[string]func(j *backup.Job){
		"nom vide":                    func(j *backup.Job) { j.Name = "" },
		"nom avec espace":             func(j *backup.Job) { j.Name = "a b" },
		"image vide":                  func(j *backup.Job) { j.Image = "" },
		"image prise pour une option": func(j *backup.Job) { j.Image = "--privileged" },
		"dépôt relatif":               func(j *backup.Job) { j.Repository = "depot" },
		"dépôt à la racine":           func(j *backup.Job) { j.Repository = "/" },
		"dépôt non nettoyé":           func(j *backup.Job) { j.Repository = "/opt/../etc" },
		"dépôt avec deux-points":      func(j *backup.Job) { j.Repository = "/opt/a:/etc" },
		"travail avec virgule":        func(j *backup.Job) { j.Work = "/opt/a,readonly=false" },
		"dépôt et travail confondus":  func(j *backup.Job) { j.Work = j.Repository },
		"volume avec virgule":         func(j *backup.Job) { j.Volumes = []string{"v,readonly=false"} },
		"volume en chemin":            func(j *backup.Job) { j.Volumes = []string{"/var/run/docker.sock"} },
		"volume en double":            func(j *backup.Job) { j.Volumes = []string{"v1", "v1"} },
		"autre dépôt":                 func(j *backup.Job) { j.Args = []string{"--repo", "/ailleurs"} },
		"autre dépôt, forme courte":   func(j *backup.Job) { j.Args = []string{"-r", "/ailleurs"} },
		"clé par fichier":             func(j *backup.Job) { j.Args = []string{"--password-file=/cle"} },
		"clé par commande":            func(j *backup.Job) { j.Args = []string{"--password-command", "cat /cle"} },
		"dépôt sans clé":              func(j *backup.Job) { j.Args = []string{"init", "--insecure-no-password"} },
		"sans profil seccomp":         func(j *backup.Job) { j.Seccomp = "" },
		"profil seccomp relatif":      func(j *backup.Job) { j.Seccomp = "seccomp.json" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			j := validJob()
			mutate(&j)
			_, err := j.DockerArgs()
			require.ErrorIs(t, err, backup.ErrInvalidJob)
		})
	}
}

func TestRun_CleParEntreeStandard(t *testing.T) {
	d := &fakeDocker{}
	out, err := backup.Run(context.Background(), d, validJob(), []byte("cle-du-depot"))
	require.NoError(t, err)
	assert.Equal(t, "ok", out)

	require.Len(t, d.calls, 2)
	assert.Equal(t, []string{"volume", "inspect", "--format", "{{.Name}}", "forgenet-app1_data", "forgenet-app1_db"}, d.calls[0])
	assert.Equal(t, "run", d.calls[1][0])
	assert.Equal(t, "cle-du-depot\n", d.stdins[1], "la clé passe par l'entrée standard")
	assert.NotContains(t, strings.Join(d.calls[1], " "), "cle-du-depot", "jamais dans les arguments")
}

func TestRun_SansVolumePasDeVerification(t *testing.T) {
	d := &fakeDocker{}
	j := validJob()
	j.Volumes = nil
	j.Args = []string{"init"}
	_, err := backup.Run(context.Background(), d, j, []byte("cle"))
	require.NoError(t, err)
	require.Len(t, d.calls, 1)
	assert.Equal(t, "run", d.calls[0][0])
}

func TestRun_VolumeIntrouvable(t *testing.T) {
	d := &fakeDocker{fail: map[string]error{"volume": errors.New("no such volume")}}
	_, err := backup.Run(context.Background(), d, validJob(), []byte("cle"))
	require.ErrorIs(t, err, backup.ErrVolumeMissing)
	require.Len(t, d.calls, 1, "rien n'est lancé : docker créerait un volume vide")
}

func TestRun_CleRefusee(t *testing.T) {
	for name, key := range map[string]string{"vide": "", "saut de ligne": "cle\nautre", "retour chariot": "cle\r"} {
		t.Run(name, func(t *testing.T) {
			d := &fakeDocker{}
			_, err := backup.Run(context.Background(), d, validJob(), []byte(key))
			require.ErrorIs(t, err, backup.ErrInvalidKey)
			assert.Empty(t, d.calls)
		})
	}
}

func TestRun_AnnulationArreteLeConteneur(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	d := &fakeDocker{onRun: cancel, fail: map[string]error{"run": context.Canceled}}
	_, err := backup.Run(ctx, d, validJob(), []byte("cle"))
	require.Error(t, err)
	require.Len(t, d.calls, 3)
	assert.Equal(t, []string{"rm", "--force", "forgenet-backup-app1"}, d.calls[2])
}

func TestRun_EchecSansAnnulationNeSupprimeRien(t *testing.T) {
	d := &fakeDocker{fail: map[string]error{"run": errors.New("exit status 1")}}
	_, err := backup.Run(context.Background(), d, validJob(), []byte("cle"))
	require.Error(t, err)
	require.Len(t, d.calls, 2, "--rm suffit quand restic s'arrête seul")
}

// Le profil est celui de Docker, moins la règle qui permet open_by_handle_at
// avec DAC_READ_SEARCH.
func TestSeccompProfile_SansOpenByHandleAt(t *testing.T) {
	var profile struct {
		DefaultAction string `json:"defaultAction"`
		Syscalls      []struct {
			Names  []string `json:"names"`
			Action string   `json:"action"`
		} `json:"syscalls"`
	}
	require.NoError(t, json.Unmarshal(backup.SeccompProfile(), &profile))
	assert.Equal(t, "SCMP_ACT_ERRNO", profile.DefaultAction, "tout ce qui n'est pas permis est refusé")
	allowed := map[string]bool{}
	for _, rule := range profile.Syscalls {
		for _, name := range rule.Names {
			assert.NotEqual(t, "open_by_handle_at", name, "aucune règle ne doit nommer open_by_handle_at")
			if rule.Action == "SCMP_ACT_ALLOW" {
				allowed[name] = true
			}
		}
	}
	// Le reste du profil de Docker est là : restic doit pouvoir lire et écrire.
	for _, name := range []string{"read", "write", "openat", "name_to_handle_at", "fsync"} {
		assert.True(t, allowed[name], "%s doit rester permis", name)
	}
	assert.Len(t, profile.Syscalls, 36, "les 37 règles de Docker 29.9.3, moins une")
}

// Sans profil donné, Run écrit le sien pour la CLI docker, puis le retire.
func TestRun_EcritLeProfilSeccompPuisLeRetire(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	var file string
	d := &fakeDocker{}
	d.onRun = func() {
		for _, a := range d.calls[len(d.calls)-1] {
			if f, ok := strings.CutPrefix(a, "seccomp="); ok {
				file = f
			}
		}
		require.NotEmpty(t, file, "--security-opt seccomp= manquant")
		got, err := os.ReadFile(file)
		require.NoError(t, err)
		assert.Equal(t, backup.SeccompProfile(), got)
	}
	j := validJob()
	j.Seccomp = ""
	_, err := backup.Run(context.Background(), d, j, []byte("cle"))
	require.NoError(t, err)
	require.NotEmpty(t, file)
	assert.NoFileExists(t, file, "le profil est retiré après le lancement")
}

// Package backup sauvegarde les volumes des applications avec restic, depuis
// un conteneur jetable lancé à partir de l'image de ForgeNet (ADR-0020).
//
// Le serveur n'a accès à aucun volume d'application, et ne doit pas en avoir :
// chaque opération passe par un conteneur qui ne voit que les volumes d'une
// application, en lecture seule, sans réseau, sans socket Docker et sans autre
// capacité que DAC_READ_SEARCH, avec un profil seccomp plus strict que celui
// de Docker (seccomp.json). La clé du dépôt arrive par l'entrée standard,
// jamais par l'environnement ni par les arguments, que `docker inspect` affiche.
package backup

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
)

// Emplacements dans le conteneur jetable.
const (
	// ResticPath est le binaire de restic dans l'image de ForgeNet, au même
	// endroit que dans l'image officielle dont il est copié (deploy/Dockerfile).
	ResticPath = "/usr/bin/restic"
	// RepositoryMount reçoit le dossier du dépôt.
	RepositoryMount = "/depot"
	// WorkMount reçoit le dossier de travail : fichiers temporaires et cache.
	// Ils vont sur le disque, pas en mémoire : un dossier temporaire en mémoire
	// ne suffit pas à un envoi vers S3 (essais de l'ADR-0020).
	WorkMount = "/travail"
	// SourcesMount contient un sous-dossier par volume sauvegardé.
	SourcesMount = "/sources"
)

// Errors.
var (
	// ErrInvalidJob : la description du conteneur est incomplète ou dangereuse.
	ErrInvalidJob = errors.New("opération de sauvegarde invalide")
	// ErrInvalidKey : la clé est vide ou contient un saut de ligne, que restic
	// prendrait pour la fin de la clé.
	ErrInvalidKey = errors.New("clé du dépôt invalide")
	// ErrVolumeMissing : un volume demandé n'existe pas. Docker en créerait un
	// vide sans prévenir, et la sauvegarde paraîtrait réussie.
	ErrVolumeMissing = errors.New("volume introuvable")
)

// seccompProfile est le profil seccomp par défaut de Docker (moby/profiles
// seccomp v0.2.4, celui de Docker 29.9.3), moins une règle : celle qui permet
// open_by_handle_at aux conteneurs qui ont DAC_READ_SEARCH. Cet appel ouvre un
// fichier par son identifiant plutôt que par son chemin, et restic n'en a pas
// besoin : le conteneur ne garde que ce qui lui sert. Un diff avec
// vendor/github.com/moby/profiles/seccomp/default.json de moby ne doit montrer
// que cette règle.
//
//go:embed seccomp.json
var seccompProfile []byte

// SeccompProfile renvoie une copie du profil seccomp du conteneur jetable.
func SeccompProfile() []byte { return bytes.Clone(seccompProfile) }

// Docker lance la CLI docker. L'entrée standard peut être nulle.
type Docker interface {
	Run(ctx context.Context, stdin io.Reader, args ...string) (string, error)
}

// Job décrit une opération de restic dans le conteneur jetable.
type Job struct {
	// Name est le nom du conteneur : il permet de le retrouver et de l'arrêter.
	Name string
	// Image est l'image du serveur en service : un code connu, comme pour une
	// mise à jour (ADR-0011).
	Image string
	// Repository est le dossier du dépôt sur l'hôte, en chemin absolu.
	Repository string
	// Work est le dossier de travail sur l'hôte, en chemin absolu.
	Work string
	// Volumes sont les volumes nommés de l'application, montés en lecture seule
	// sous SourcesMount/<nom>.
	Volumes []string
	// Args sont les arguments de restic, sans --repo ni option de clé.
	Args []string
	// Seccomp est le fichier du profil seccomp, en chemin absolu, lu par la
	// CLI docker. Laissé vide, Run écrit SeccompProfile dans un fichier
	// temporaire et le retire après.
	Seccomp string
}

// Noms acceptés par Docker pour un conteneur ou un volume.
var dockerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// Options de restic que Job pose lui-même, ou qui feraient passer la clé
// ailleurs que par l'entrée standard.
var reservedArgs = []string{
	"-r", "--repo", "--repository-file",
	"-p", "--password-file", "--password-command", "--insecure-no-password",
}

// DockerArgs renvoie les arguments de `docker run` du conteneur jetable.
func (j Job) DockerArgs() ([]string, error) {
	if err := j.validate(); err != nil {
		return nil, err
	}
	args := []string{
		"run", "--interactive", "--rm", "--name", j.Name,
		// Rangé parmi les conteneurs de ForgeNet, pas parmi les applications.
		"--label", orchestrator.SystemLabel + "=true",
		// root, pour lire les fichiers de n'importe quel propriétaire ; mais
		// sans aucune capacité sauf celle de lire (DAC_READ_SEARCH) : il ne
		// peut ni écrire dans un volume, ni changer un propriétaire.
		"--user", "0:0",
		"--cap-drop", "ALL",
		"--cap-add", "DAC_READ_SEARCH",
		"--security-opt", "no-new-privileges",
		"--security-opt", "seccomp=" + j.Seccomp,
		"--network", "none",
		"--read-only",
		"--entrypoint", ResticPath,
		// restic reste petit (essais de l'ADR-0020) : pas de limite stricte de
		// mémoire, qui tue une restauration à cause des écritures en attente.
		"--env", "GOMAXPROCS=2",
		"--env", "TMPDIR=" + WorkMount,
		"--env", "RESTIC_CACHE_DIR=" + path.Join(WorkMount, "cache"),
		// -v crée le dossier s'il manque, à root : c'est le propriétaire
		// qu'il faut au conteneur, qui n'a pas le droit de contourner les
		// permissions en écriture.
		"--volume", j.Repository + ":" + RepositoryMount,
		"--volume", j.Work + ":" + WorkMount,
	}
	for _, v := range j.Volumes {
		// --mount, pas -v : la forme est sans ambiguïté et « readonly » y est
		// explicite. L'existence du volume est vérifiée avant (Run).
		args = append(args, "--mount",
			"type=volume,source="+v+",target="+path.Join(SourcesMount, v)+",readonly")
	}
	args = append(args, j.Image, "--repo", RepositoryMount)
	return append(args, j.Args...), nil
}

func (j Job) validate() error {
	if !dockerName.MatchString(j.Name) {
		return fmt.Errorf("%w : nom de conteneur %q", ErrInvalidJob, j.Name)
	}
	if j.Image == "" || strings.HasPrefix(j.Image, "-") {
		return fmt.Errorf("%w : image %q", ErrInvalidJob, j.Image)
	}
	for _, dir := range []string{j.Repository, j.Work} {
		if !path.IsAbs(dir) || path.Clean(dir) != dir || dir == "/" || strings.ContainsAny(dir, ":,") {
			return fmt.Errorf("%w : dossier %q (chemin absolu de l'hôte attendu)", ErrInvalidJob, dir)
		}
	}
	// Sans profil, Docker appliquerait le sien, qui permet open_by_handle_at.
	if !path.IsAbs(j.Seccomp) || path.Clean(j.Seccomp) != j.Seccomp {
		return fmt.Errorf("%w : profil seccomp %q (chemin absolu attendu)", ErrInvalidJob, j.Seccomp)
	}
	if j.Repository == j.Work {
		return fmt.Errorf("%w : le dépôt et le dossier de travail doivent être distincts", ErrInvalidJob)
	}
	seen := make(map[string]bool, len(j.Volumes))
	for _, v := range j.Volumes {
		if !dockerName.MatchString(v) || seen[v] {
			return fmt.Errorf("%w : volume %q", ErrInvalidJob, v)
		}
		seen[v] = true
	}
	for _, a := range j.Args {
		for _, r := range reservedArgs {
			if a == r || strings.HasPrefix(a, r+"=") {
				return fmt.Errorf("%w : l'option %s est réservée", ErrInvalidJob, r)
			}
		}
	}
	return nil
}

// cleanupTimeout borne l'arrêt d'un conteneur après une annulation.
const cleanupTimeout = 30 * time.Second

// Run lance l'opération et renvoie la sortie de restic. key ouvre le dépôt :
// elle passe par l'entrée standard, que restic lit quand ce n'est pas un
// terminal.
//
// Si ctx est annulé, le conteneur est arrêté : tuer la CLI docker ne
// l'arrêterait pas.
func Run(ctx context.Context, d Docker, j Job, key []byte) (string, error) {
	if len(key) == 0 || bytes.ContainsAny(key, "\r\n") {
		return "", ErrInvalidKey
	}
	if j.Seccomp == "" {
		file, err := writeSeccompProfile()
		if err != nil {
			return "", err
		}
		defer func() { _ = os.Remove(file) }()
		j.Seccomp = file
	}
	args, err := j.DockerArgs()
	if err != nil {
		return "", err
	}
	if len(j.Volumes) > 0 {
		inspect := append([]string{"volume", "inspect", "--format", "{{.Name}}"}, j.Volumes...)
		if _, err := d.Run(ctx, nil, inspect...); err != nil {
			return "", fmt.Errorf("%w : %w", ErrVolumeMissing, err)
		}
	}
	stdin := bytes.NewReader(append(append(make([]byte, 0, len(key)+1), key...), '\n'))
	out, err := d.Run(ctx, stdin, args...)
	if ctx.Err() != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		_, _ = d.Run(cleanup, nil, "rm", "--force", j.Name)
	}
	return out, err
}

// writeSeccompProfile écrit le profil dans le dossier temporaire du serveur
// (un tmpfs dans le conteneur de ForgeNet) : la CLI docker lit le fichier et
// en envoie le contenu au démon.
func writeSeccompProfile() (string, error) {
	f, err := os.CreateTemp("", "forgenet-seccomp-*.json")
	if err != nil {
		return "", fmt.Errorf("profil seccomp : %w", err)
	}
	_, werr := f.Write(seccompProfile)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("profil seccomp : %w", werr)
	}
	return f.Name(), nil
}

// CLI lance la CLI docker, sans shell.
type CLI struct{}

// Run exécute « docker args… » et renvoie sa sortie standard et d'erreur.
func (CLI) Run(ctx context.Context, stdin io.Reader, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // arguments construits par Job, sans shell
	cmd.Stdin = stdin
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		return string(out), fmt.Errorf("docker %s : %w : %s", args[0], err, msg)
	}
	return string(out), nil
}

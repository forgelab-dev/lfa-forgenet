package certwatch

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
)

// maxLogBytes borne la lecture des journaux de Caddy : au-delà, seule la fin
// est gardée, c'est elle qui porte le dernier essai.
const maxLogBytes = 8 << 20

// LogReader lit les journaux d'un conteneur ; *docker.Engine l'implémente.
type LogReader interface {
	Logs(ctx context.Context, id string, opts orchestrator.LogOptions, emit func(orchestrator.LogChunk) error) error
}

// CaddyLogs retrouve, dans les journaux du conteneur de Caddy, le dernier
// échec de renouvellement de chaque domaine.
type CaddyLogs struct {
	Reader    LogReader
	Container string
}

// Failures lit les journaux depuis since et renvoie, par nom de domaine, la
// raison du dernier échec en français clair. Un certificat obtenu ensuite
// efface l'échec.
func (c CaddyLogs) Failures(ctx context.Context, since time.Time) (map[string]string, error) {
	var buf bytes.Buffer
	err := c.Reader.Logs(ctx, c.Container, orchestrator.LogOptions{Since: since, Stdout: true, Stderr: true}, func(ch orchestrator.LogChunk) error {
		buf.Write(ch.Data)
		if buf.Len() > maxLogBytes {
			// La première ligne gardée est coupée : elle n'est pas du JSON
			// valide et sera ignorée.
			tail := append([]byte(nil), buf.Bytes()[buf.Len()-maxLogBytes/2:]...)
			buf.Reset()
			buf.Write(tail)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return parseFailures(&buf), nil
}

// caddyLine est une ligne du journal JSON de Caddy, réduite aux champs utiles.
type caddyLine struct {
	Level      string `json:"level"`
	Logger     string `json:"logger"`
	Msg        string `json:"msg"`
	Identifier string `json:"identifier"`
	Error      string `json:"error"`
}

func parseFailures(r *bytes.Buffer) map[string]string {
	failures := map[string]string{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var l caddyLine
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Identifier == "" || !strings.HasPrefix(l.Logger, "tls") {
			continue
		}
		host := strings.ToLower(l.Identifier)
		switch {
		case strings.Contains(l.Msg, "successfully"):
			delete(failures, host)
		case l.Error != "" && (l.Level == "error" || l.Level == "warn"):
			failures[host] = Explain(l.Error)
		}
	}
	return failures
}

// Explain traduit l'erreur d'un renouvellement en une phrase pour
// l'administrateur. Le texte brut de l'erreur n'est pas repris.
func Explain(err string) string {
	e := strings.ToLower(err)
	switch {
	case strings.Contains(e, "acme:error:ratelimited") || strings.Contains(e, "too many certificates"):
		return "la limite de Let's Encrypt est atteinte pour ce domaine ; Caddy réessaiera plus tard"
	case strings.Contains(e, "acme:error:dns") || strings.Contains(e, "nxdomain") || strings.Contains(e, "no valid a records"):
		return "le nom de domaine ne pointe plus vers ce serveur : vérifiez ses enregistrements DNS"
	case strings.Contains(e, "acme:error:caa"):
		return "un enregistrement CAA du domaine n'autorise pas Let's Encrypt"
	case strings.Contains(e, "acme:error:connection") || strings.Contains(e, "timeout during connect") || strings.Contains(e, "connection refused"):
		return "Let's Encrypt n'a pas pu joindre ce serveur : le port 80 est sans doute fermé ou filtré"
	case strings.Contains(e, "acme:error:unauthorized") || strings.Contains(e, "acme:error:incorrectresponse"):
		return "la vérification de Let's Encrypt a échoué : la réponse ne venait pas de ce serveur"
	default:
		return "le renouvellement a échoué pour une raison que ForgeNet ne reconnaît pas ; les journaux de Caddy la donnent"
	}
}

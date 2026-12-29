package certwatch

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
)

// Lignes au format du journal JSON de Caddy 2.
const caddyLog = `{"level":"info","ts":1767225600,"logger":"tls.renew","msg":"renewing certificate","identifier":"a.example"}
{"level":"error","ts":1767225601,"logger":"tls.renew","msg":"could not get certificate from issuer","identifier":"a.example","issuer":"acme-v02.api.letsencrypt.org-directory","error":"HTTP 400 urn:ietf:params:acme:error:connection - 203.0.113.7: Timeout during connect (likely firewall problem)"}
{"level":"error","ts":1767225602,"logger":"tls.obtain","msg":"could not get certificate from issuer","identifier":"B.example","error":"HTTP 429 urn:ietf:params:acme:error:rateLimited - too many certificates (5) already issued"}
pas du JSON, une ligne écrite par autre chose
{"level":"error","ts":1767225603,"logger":"http.log.error","msg":"handshake","identifier":"c.example","error":"EOF"}
{"level":"error","ts":1767225604,"logger":"tls.renew","msg":"could not get certificate from issuer","identifier":"d.example","error":"urn:ietf:params:acme:error:dns - NXDOMAIN looking up A for d.example"}
{"level":"info","ts":1767225605,"logger":"tls.renew","msg":"certificate renewed successfully","identifier":"d.example"}
`

type fakeLogs struct {
	chunks []string
	err    error
	opts   orchestrator.LogOptions
	id     string
}

func (f *fakeLogs) Logs(_ context.Context, id string, opts orchestrator.LogOptions, emit func(orchestrator.LogChunk) error) error {
	f.id, f.opts = id, opts
	for _, c := range f.chunks {
		if err := emit(orchestrator.LogChunk{Stream: orchestrator.Stderr, Data: []byte(c)}); err != nil {
			return err
		}
	}
	return f.err
}

func TestCaddyLogsFindsTheLastFailure(t *testing.T) {
	// Les morceaux coupent les lignes n'importe où, comme le flux de Docker.
	cut := len(caddyLog) / 3
	logs := &fakeLogs{chunks: []string{caddyLog[:cut], caddyLog[cut : 2*cut], caddyLog[2*cut:]}}
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	got, err := CaddyLogs{Reader: logs, Container: "forgenet-caddy"}.Failures(context.Background(), since)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"a.example": Explain("urn:ietf:params:acme:error:connection"),
		"b.example": Explain("urn:ietf:params:acme:error:rateLimited"),
	}, got, "c.example n'est pas un renouvellement, d.example a fini par réussir")
	assert.Equal(t, "forgenet-caddy", logs.id)
	assert.Equal(t, since, logs.opts.Since)
	assert.True(t, logs.opts.Stdout && logs.opts.Stderr)
}

func TestCaddyLogsError(t *testing.T) {
	_, err := CaddyLogs{Reader: &fakeLogs{err: errors.New("démon injoignable")}}.Failures(context.Background(), time.Time{})
	require.Error(t, err)
}

func TestCaddyLogsKeepsTheEndOfLongLogs(t *testing.T) {
	filler := strings.Repeat(`{"level":"info","logger":"http","msg":"bruit"}`+"\n", maxLogBytes/40)
	last := `{"level":"error","logger":"tls.renew","msg":"x","identifier":"a.example","error":"urn:ietf:params:acme:error:caa"}` + "\n"
	logs := &fakeLogs{chunks: []string{filler, filler, last}}

	got, err := CaddyLogs{Reader: logs}.Failures(context.Background(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a.example": Explain("acme:error:caa")}, got)
}

func TestExplain(t *testing.T) {
	cases := map[string]string{
		"urn:ietf:params:acme:error:rateLimited":        "limite de Let's Encrypt",
		"NXDOMAIN looking up A":                         "DNS",
		"no valid A records found for a.example":        "DNS",
		"urn:ietf:params:acme:error:caa":                "CAA",
		"dial tcp 203.0.113.7:80: connection refused":   "port 80",
		"urn:ietf:params:acme:error:unauthorized - 404": "ne venait pas de ce serveur",
		"quelque chose d'inattendu":                     "journaux de Caddy",
	}
	for in, want := range cases {
		assert.Contains(t, Explain(in), want, in)
		assert.NotContains(t, Explain(in), in, "le texte brut de l'erreur ne sort pas")
	}
}

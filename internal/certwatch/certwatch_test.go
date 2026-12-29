package certwatch

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var day = 24 * time.Hour

type fakeProbe map[string]time.Time

func (f fakeProbe) NotAfter(_ context.Context, host string) (time.Time, error) {
	t, ok := f[host]
	if !ok {
		return time.Time{}, errors.New("connexion refusée")
	}
	return t, nil
}

type fakeFailures struct {
	reasons map[string]string
	err     error
	since   time.Time
}

func (f *fakeFailures) Failures(_ context.Context, since time.Time) (map[string]string, error) {
	f.since = since
	return f.reasons, f.err
}

type recorder struct {
	mu     sync.Mutex
	alerts []Alert
}

func (r *recorder) Notify(_ context.Context, a Alert) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alerts = append(r.alerts, a)
}

func staticHosts(hosts ...string) Hosts {
	return func(context.Context) ([]string, error) { return hosts, nil }
}

func newWatcher(hosts Hosts, probe Prober, failures Failures, now *time.Time) (*Watcher, *recorder) {
	rec := &recorder{}
	w := New(hosts, probe, failures, rec, zerolog.Nop())
	w.now = func() time.Time { return *now }
	return w, rec
}

func TestLevelAt(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := map[time.Duration]Level{
		60 * day:           OK,
		14*day + time.Hour: OK,
		14 * day:           Soon,
		4 * day:            Soon,
		3 * day:            Urgent,
		time.Hour:          Urgent,
		0:                  Expired,
		-day:               Expired,
	}
	for left, want := range cases {
		assert.Equal(t, want, LevelAt(now, now.Add(left)), "reste %s", left)
	}
}

func TestCheckAlertsOncePerThreshold(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	probe := fakeProbe{
		"valide.example": now.Add(365 * day),
		"proche.example": now.Add(10 * day),
		"expire.example": now.Add(-day),
	}
	w, rec := newWatcher(staticHosts("valide.example", "proche.example", "expire.example"), probe, nil, &now)

	sent := w.Check(context.Background())
	require.Len(t, sent, 2)
	assert.Equal(t, "expire.example", sent[0].Host)
	assert.Equal(t, Expired, sent[0].Level)
	assert.Equal(t, "proche.example", sent[1].Host)
	assert.Equal(t, Soon, sent[1].Level)
	assert.Equal(t, sent, rec.alerts)

	// Le lendemain, rien n'a changé de seuil : aucun nouveau message.
	now = now.Add(day)
	assert.Empty(t, w.Check(context.Background()))

	// À 3 jours, le certificat proche repasse un seuil.
	now = now.Add(6 * day)
	sent = w.Check(context.Background())
	require.Len(t, sent, 1)
	assert.Equal(t, "proche.example", sent[0].Host)
	assert.Equal(t, Urgent, sent[0].Level)

	// Renouvelé, il repart de zéro ; s'il approche de nouveau, on prévient de nouveau.
	probe["proche.example"] = now.Add(90 * day)
	assert.Empty(t, w.Check(context.Background()))
	now = now.Add(80 * day)
	sent = w.Check(context.Background())
	require.Len(t, sent, 1)
	assert.Equal(t, Soon, sent[0].Level)
}

func TestCheckGivesTheRenewalFailure(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	failures := &fakeFailures{reasons: map[string]string{"proche.example": Explain("urn:ietf:params:acme:error:dns")}}
	probe := fakeProbe{"proche.example": now.Add(2 * day), "autre.example": now.Add(5 * day)}
	w, _ := newWatcher(staticHosts("proche.example", "autre.example"), probe, failures, &now)

	sent := w.Check(context.Background())
	require.Len(t, sent, 2)
	assert.Empty(t, sent[0].Reason, "autre.example n'a pas d'échec connu")
	assert.Contains(t, sent[1].Reason, "DNS")
	assert.Equal(t, now.Add(-30*day), failures.since)
}

func TestCheckWithoutReadableLogsStillAlerts(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	failures := &fakeFailures{err: errors.New("démon injoignable")}
	w, _ := newWatcher(staticHosts("proche.example"), fakeProbe{"proche.example": now.Add(2 * day)}, failures, &now)

	sent := w.Check(context.Background())
	require.Len(t, sent, 1)
	assert.Empty(t, sent[0].Reason)
}

func TestCheckSkipsUnreadableCertificates(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	w, _ := newWatcher(staticHosts("absent.example", "proche.example"), fakeProbe{"proche.example": now.Add(2 * day)}, nil, &now)

	sent := w.Check(context.Background())
	require.Len(t, sent, 1)
	assert.Equal(t, "proche.example", sent[0].Host)
	assert.True(t, w.failing["absent.example"])
}

func TestCheckForgetsRemovedDomains(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	hosts := []string{"proche.example"}
	list := func(context.Context) ([]string, error) { return hosts, nil }
	w, _ := newWatcher(list, fakeProbe{"proche.example": now.Add(2 * day)}, nil, &now)

	require.Len(t, w.Check(context.Background()), 1)
	hosts = nil
	w.Check(context.Background())
	hosts = []string{"proche.example"}
	assert.Len(t, w.Check(context.Background()), 1, "un domaine retiré puis remis est suivi de nouveau")
}

func TestMessage(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	soon := Alert{Host: "a.example", NotAfter: now.Add(10*day + time.Hour), Level: Soon, now: now}
	assert.Equal(t, "Le certificat HTTPS de a.example expire dans 10 jours, le 11/01/2027 à 13:00 UTC, et Caddy ne l'a pas encore renouvelé.", soon.Message())

	urgent := Alert{Host: "a.example", NotAfter: now.Add(5 * time.Hour), Level: Urgent, now: now, Reason: "la raison"}
	assert.Equal(t, "Le certificat HTTPS de a.example expire dans moins d'un jour, le 01/01/2027 à 17:00 UTC, et Caddy ne l'a pas encore renouvelé. Dernier échec du renouvellement : la raison.", urgent.Message())

	expired := Alert{Host: "a.example", NotAfter: now.Add(-day), Level: Expired, now: now}
	assert.Equal(t, "Le certificat HTTPS de a.example a expiré le 31/12/2026 à 12:00 UTC : les visiteurs voient une erreur de sécurité.", expired.Message())
}

func TestStartAndShutdown(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	w, rec := newWatcher(staticHosts("proche.example"), fakeProbe{"proche.example": now.Add(2 * day)}, nil, &now)
	w.first = time.Millisecond

	done := make(chan error, 1)
	go func() { done <- w.Start() }()
	require.Eventually(t, func() bool {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		return len(rec.alerts) == 1
	}, time.Second, 5*time.Millisecond)
	require.NoError(t, w.Shutdown(context.Background()))
	require.NoError(t, <-done)
}

func TestShutdownBeforeStart(t *testing.T) {
	now := time.Now()
	w, _ := newWatcher(staticHosts(), fakeProbe{}, nil, &now)
	require.NoError(t, w.Shutdown(context.Background()))
	require.NoError(t, w.Start())
}

// serveCert sert en TLS un certificat pour names, valable jusqu'à notAfter.
func serveCert(t *testing.T, notAfter time.Time, names ...string) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: names[0]},
		DNSNames:     names,
		NotBefore:    notAfter.Add(-90 * day),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	cfg := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, MinVersion: tls.VersionTLS12}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				_ = c.(*tls.Conn).Handshake()
				_ = c.Close()
			}()
		}
	}()
	return ln.Addr().String()
}

func TestTLSProbeReadsTheServedCertificate(t *testing.T) {
	cases := map[string]time.Time{
		"valide": time.Now().Add(60 * day),
		"proche": time.Now().Add(2 * day),
		"expiré": time.Now().Add(-day),
	}
	for name, notAfter := range cases {
		t.Run(name, func(t *testing.T) {
			addr := serveCert(t, notAfter.Truncate(time.Second), "a.example")
			got, err := TLSProbe{Address: addr, Timeout: 2 * time.Second}.NotAfter(context.Background(), "a.example")
			require.NoError(t, err)
			assert.True(t, got.Equal(notAfter.Truncate(time.Second)), "lu %s, attendu %s", got, notAfter)
		})
	}
}

func TestTLSProbeRejectsACertificateForAnotherName(t *testing.T) {
	addr := serveCert(t, time.Now().Add(60*day), "autre.example")
	_, err := TLSProbe{Address: addr, Timeout: 2 * time.Second}.NotAfter(context.Background(), "a.example")
	require.ErrorIs(t, err, ErrNoCertificate)
}

func TestTLSProbeUnreachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	_, err = TLSProbe{Address: addr, Timeout: time.Second}.NotAfter(context.Background(), "a.example")
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), "a.example") && errors.Is(err, ErrNoCertificate))
}

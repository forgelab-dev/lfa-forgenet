package certwatch

import (
	"bytes"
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
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var day = 24 * time.Hour

// fakeProbe sert des certificats de 90 jours, qui expirent à la date donnée.
type fakeProbe map[string]time.Time

func (f fakeProbe) Validity(_ context.Context, host string) (Validity, error) {
	t, ok := f[host]
	if !ok {
		return Validity{}, errors.New("remote error: tls: internal error")
	}
	return Validity{NotBefore: t.Add(-90 * day), NotAfter: t}, nil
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

func TestLevelAtFollowsTheLifetime(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		lifetime, left time.Duration
		want           Level
	}{
		// 90 jours : 15 jours, puis 3 jours.
		{90 * day, 60 * day, OK},
		{90 * day, 15*day + time.Hour, OK},
		{90 * day, 15 * day, Soon},
		{90 * day, 4 * day, Soon},
		{90 * day, 3 * day, Urgent},
		{90 * day, time.Hour, Urgent},
		{90 * day, 0, Expired},
		{90 * day, -day, Expired},
		// 45 jours : Caddy renouvelle à 15 jours, l'alerte attend 7,5 jours.
		{45 * day, 14 * day, OK},
		{45 * day, 7*day + 13*time.Hour, OK},
		{45 * day, 7*day + 12*time.Hour, Soon},
		{45 * day, 2 * day, Soon},
		{45 * day, 36 * time.Hour, Urgent},
		// 6 jours : un certificat neuf est calme, 1 jour puis 4,8 heures.
		{6 * day, 6 * day, OK},
		{6 * day, day + time.Minute, OK},
		{6 * day, day, Soon},
		{6 * day, 5 * time.Hour, Soon},
		{6 * day, 4*time.Hour + 48*time.Minute, Urgent},
		{6 * day, 0, Expired},
		// Durée illisible : on compte comme pour 90 jours.
		{0, 15 * day, Soon},
		{0, 16 * day, OK},
	}
	for _, c := range cases {
		notAfter := now.Add(c.left)
		v := Validity{NotBefore: notAfter.Add(-c.lifetime), NotAfter: notAfter}
		assert.Equal(t, c.want, LevelAt(now, v), "durée %s, reste %s", c.lifetime, c.left)
	}
}

func TestShortCertificatesAlertOnlyWhenRenewalLags(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var v Validity
	probe := probeFunc(func(string) (Validity, error) { return v, nil })
	w, rec := newWatcher(staticHosts("court.example"), probe, nil, &now)

	// Renouvelé chaque fois à mi-vie, comme Caddy le fait pour 6 jours : jamais d'alerte.
	for i := 0; i < 10; i++ {
		v = Validity{NotBefore: now, NotAfter: now.Add(6 * day)}
		w.Check(context.Background())
		now = now.Add(3 * day)
	}
	assert.Empty(t, rec.alerts)

	// Sans renouvellement, on prévient à 1 jour.
	v = Validity{NotBefore: now.Add(-5 * day), NotAfter: now.Add(day)}
	sent := w.Check(context.Background())
	require.Len(t, sent, 1)
	assert.Equal(t, Soon, sent[0].Level)
}

func TestNextCheckFollowsTheShortestCertificate(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	lifetimes := map[string]time.Duration{"long.example": 90 * day}
	probe := probeFunc(func(host string) (Validity, error) {
		d, ok := lifetimes[host]
		if !ok {
			return Validity{}, errors.New("remote error: tls: internal error")
		}
		return Validity{NotBefore: now, NotAfter: now.Add(d)}, nil
	})
	w, _ := newWatcher(staticHosts("long.example", "court.example", "bizarre.example"), probe, nil, &now)

	assert.Equal(t, day, w.next(), "avant toute vérification")
	w.Check(context.Background())
	assert.Equal(t, day, w.next(), "90 jours, et un certificat illisible ne compte pas")

	lifetimes["court.example"] = 6 * day
	w.Check(context.Background())
	assert.Equal(t, 6*day/30, w.next(), "6 jours : toutes les 4,8 heures")

	lifetimes["bizarre.example"] = 10 * time.Hour
	w.Check(context.Background())
	assert.Equal(t, time.Hour, w.next(), "jamais moins d'une heure")
}

func TestUnrenewedShortCertificateGetsBothAlertsInTime(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	v := Validity{NotBefore: now, NotAfter: now.Add(6 * day)}
	probe := probeFunc(func(string) (Validity, error) { return v, nil })
	w, rec := newWatcher(staticHosts("court.example"), probe, nil, &now)

	// Jamais renouvelé, vérifié au rythme que donne next.
	for now.Before(v.NotAfter.Add(day)) {
		w.Check(context.Background())
		now = now.Add(w.next())
	}
	require.Len(t, rec.alerts, 3)
	assert.Equal(t, Soon, rec.alerts[0].Level)
	assert.Greater(t, rec.alerts[0].NotAfter.Sub(rec.alerts[0].now), 19*time.Hour, "« bientôt » prévient près d'un jour avant")
	assert.Equal(t, Urgent, rec.alerts[1].Level)
	assert.Greater(t, rec.alerts[1].NotAfter.Sub(rec.alerts[1].now), time.Duration(0), "« urgent » arrive avant l'expiration")
	assert.Equal(t, Expired, rec.alerts[2].Level)
}

type probeFunc func(host string) (Validity, error)

func (f probeFunc) Validity(_ context.Context, host string) (Validity, error) { return f(host) }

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

func TestUnreadableCertificateGivesTheReasonOnce(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	failures := &fakeFailures{reasons: map[string]string{"nouveau.example": Explain("urn:ietf:params:acme:error:dns")}}
	var logs bytes.Buffer
	ready := false
	probe := probeFunc(func(string) (Validity, error) {
		if !ready {
			return Validity{}, errors.New("remote error: tls: internal error")
		}
		return Validity{NotBefore: now, NotAfter: now.Add(90 * day)}, nil
	})
	w := New(staticHosts("nouveau.example"), probe, failures, &recorder{}, zerolog.New(&logs))
	w.now = func() time.Time { return now }

	w.Check(context.Background())
	line := logs.String()
	assert.Contains(t, line, "certificat illisible")
	assert.Contains(t, line, `"domaine":"nouveau.example"`)
	assert.Contains(t, line, `"raison":"`+Explain("urn:ietf:params:acme:error:dns"))

	// Toujours illisible le lendemain : rien de plus dans le journal.
	logs.Reset()
	now = now.Add(day)
	w.Check(context.Background())
	assert.Empty(t, logs.String())

	// Le certificat arrive : une ligne, puis de nouveau la raison si ça recasse.
	ready = true
	w.Check(context.Background())
	assert.Contains(t, logs.String(), "certificat de nouveau lisible")
	logs.Reset()
	ready = false
	w.Check(context.Background())
	assert.Contains(t, logs.String(), `"raison":`)
}

func TestUnreadableCertificateWithoutKnownReason(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var logs bytes.Buffer
	w := New(staticHosts("absent.example"), fakeProbe{}, &fakeFailures{}, &recorder{}, zerolog.New(&logs))
	w.now = func() time.Time { return now }

	w.Check(context.Background())
	assert.Contains(t, logs.String(), "certificat illisible")
	assert.NotContains(t, logs.String(), "raison")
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

func TestStartChecksAgainSoonerForAShortCertificate(t *testing.T) {
	// Un certificat de 150 ms : son trentième, 5 ms, est l'écart que next() donne.
	var checks atomic.Int32
	probe := probeFunc(func(string) (Validity, error) {
		checks.Add(1)
		now := time.Now()
		return Validity{NotBefore: now, NotAfter: now.Add(150 * time.Millisecond)}, nil
	})
	w := New(staticHosts("court.example"), probe, nil, &recorder{}, zerolog.Nop())
	w.first = time.Millisecond
	w.minGap = time.Millisecond

	done := make(chan error, 1)
	go func() { done <- w.Start() }()
	require.Eventually(t, func() bool { return checks.Load() >= 3 }, time.Second, time.Millisecond,
		"Start doit attendre next(), pas l'intervalle d'un jour")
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
			got, err := TLSProbe{Address: addr, Timeout: 2 * time.Second}.Validity(context.Background(), "a.example")
			require.NoError(t, err)
			want := notAfter.Truncate(time.Second)
			assert.True(t, got.NotAfter.Equal(want), "lu %s, attendu %s", got.NotAfter, want)
			assert.True(t, got.NotBefore.Equal(want.Add(-90*day)), "début lu %s", got.NotBefore)
			assert.Equal(t, 90*day, got.Lifetime())
		})
	}
}

func TestTLSProbeRejectsACertificateForAnotherName(t *testing.T) {
	addr := serveCert(t, time.Now().Add(60*day), "autre.example")
	_, err := TLSProbe{Address: addr, Timeout: 2 * time.Second}.Validity(context.Background(), "a.example")
	require.ErrorIs(t, err, ErrNoCertificate)
}

func TestTLSProbeUnreachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	_, err = TLSProbe{Address: addr, Timeout: time.Second}.Validity(context.Background(), "a.example")
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), "a.example") && errors.Is(err, ErrNoCertificate))
}

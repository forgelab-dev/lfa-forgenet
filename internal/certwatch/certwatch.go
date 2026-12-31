// Package certwatch prévient avant qu'un certificat HTTPS expire (#233).
//
// Caddy renouvelle seul les certificats, mais un renouvellement qui échoue
// (DNS changé, port 80 fermé, limite de Let's Encrypt) laisse le certificat
// expirer sans que personne le sache. Chaque jour, le Watcher lit la date
// d'expiration servie pour chaque domaine et prévient quand il ne reste qu'un
// sixième de la durée du certificat, puis un trentième, et une fois expiré.
package certwatch

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// Seuils de l'alerte, en part de la durée du certificat : « bientôt » quand il
// en reste un sixième, « urgent » quand il en reste un trentième. Caddy
// renouvelle quand il reste un tiers : au premier seuil, il essaie déjà depuis
// la moitié de ce temps. Les seuils suivent la durée parce que Let's Encrypt la
// raccourcit (90, puis 64 et 45 jours, et 6 jours en option) : pour 90 jours,
// 15 jours et 3 jours ; pour 45, 7,5 jours et 1,5 jour ; pour 6, 1 jour et
// 4,8 heures. La vérification suit : elle revient au moins une fois par
// trentième de la durée du plus court certificat vu, pour ne pas sauter le
// seuil « urgent » d'un certificat de 6 jours.
const (
	SoonShare   = 6
	UrgentShare = 30
)

// defaultLifetime sert quand le certificat ne donne pas de durée lisible.
const defaultLifetime = 90 * 24 * time.Hour

// minInterval borne l'écart entre deux vérifications, pour un certificat
// anormalement court. Les tests le raccourcissent par le champ minGap.
const minInterval = time.Hour

// Validity est la période de validité d'un certificat.
type Validity struct {
	NotBefore time.Time
	NotAfter  time.Time
}

// Lifetime est la durée du certificat, 90 jours si elle est illisible.
func (v Validity) Lifetime() time.Duration {
	if d := v.NotAfter.Sub(v.NotBefore); d > 0 {
		return d
	}
	return defaultLifetime
}

// Level est l'état d'un certificat, du plus calme au plus grave.
type Level int

// Les états d'un certificat.
const (
	OK Level = iota
	Soon
	Urgent
	Expired
)

// LevelAt classe un certificat selon le temps qui lui reste, rapporté à sa
// durée.
func LevelAt(now time.Time, v Validity) Level {
	left := v.NotAfter.Sub(now)
	lifetime := v.Lifetime()
	switch {
	case left <= 0:
		return Expired
	case left <= lifetime/UrgentShare:
		return Urgent
	case left <= lifetime/SoonShare:
		return Soon
	default:
		return OK
	}
}

// Alert est un certificat qui approche de son expiration, ou l'a passée.
type Alert struct {
	Host     string
	NotAfter time.Time
	Level    Level
	// Reason est la raison du dernier échec de renouvellement, en français
	// clair ; vide si Caddy n'en a pas laissé.
	Reason string
	now    time.Time
}

// Message est le texte de l'alerte, sans secret ni extrait de journal.
func (a Alert) Message() string {
	date := a.NotAfter.UTC().Format("02/01/2006 à 15:04 UTC")
	var msg string
	if a.Level == Expired {
		msg = fmt.Sprintf("Le certificat HTTPS de %s a expiré le %s : les visiteurs voient une erreur de sécurité.", a.Host, date)
	} else {
		msg = fmt.Sprintf("Le certificat HTTPS de %s expire %s, le %s, et Caddy ne l'a pas encore renouvelé.", a.Host, inDays(a.NotAfter.Sub(a.now)), date)
	}
	if a.Reason != "" {
		msg += " Dernier échec du renouvellement : " + a.Reason + "."
	}
	return msg
}

func inDays(d time.Duration) string {
	days := int(d / (24 * time.Hour))
	switch days {
	case 0:
		return "dans moins d'un jour"
	case 1:
		return "dans 1 jour"
	default:
		return fmt.Sprintf("dans %d jours", days)
	}
}

// Hosts donne les noms de domaine servis par Caddy.
type Hosts func(ctx context.Context) ([]string, error)

// Prober lit la période de validité du certificat servi pour un nom.
type Prober interface {
	Validity(ctx context.Context, host string) (Validity, error)
}

// Failures donne, par nom de domaine, la raison du dernier échec de
// renouvellement ; CaddyLogs l'implémente.
type Failures interface {
	Failures(ctx context.Context, since time.Time) (map[string]string, error)
}

// Notifier transmet une alerte. Les canaux de #169 et #171 l'implémenteront ;
// en attendant, LogNotifier l'écrit dans le journal du serveur.
type Notifier interface {
	Notify(ctx context.Context, a Alert)
}

// LogNotifier écrit l'alerte dans le journal du serveur.
type LogNotifier struct{ Logger zerolog.Logger }

// Notify journalise l'alerte, en erreur une fois le certificat expiré.
func (n LogNotifier) Notify(_ context.Context, a Alert) {
	ev := n.Logger.Warn()
	if a.Level == Expired {
		ev = n.Logger.Error()
	}
	ev.Str("domaine", a.Host).Time("expire", a.NotAfter).Msg(a.Message())
}

// Watcher vérifie les certificats chaque jour, plus souvent pour un certificat
// court.
type Watcher struct {
	hosts    Hosts
	probe    Prober
	failures Failures // nil : pas de raison donnée
	notify   Notifier
	interval time.Duration
	minGap   time.Duration // minInterval, sauf en test
	first    time.Duration
	now      func() time.Time
	logger   zerolog.Logger

	mu       sync.Mutex
	notified map[string]Level // dernier seuil signalé, par domaine
	failing  map[string]bool  // domaines dont la lecture échoue, pour ne journaliser qu'au changement
	shortest time.Duration    // durée du plus court certificat lu à la dernière vérification
	cancel   context.CancelFunc
	stopped  bool
	done     chan struct{}
}

// New prépare la vérification ; failures peut être nil.
func New(hosts Hosts, probe Prober, failures Failures, notify Notifier, logger zerolog.Logger) *Watcher {
	return &Watcher{
		hosts: hosts, probe: probe, failures: failures, notify: notify,
		interval: 24 * time.Hour, minGap: minInterval, first: time.Minute, now: time.Now,
		logger:   logger.With().Str("component", "certwatch").Logger(),
		notified: map[string]Level{}, failing: map[string]bool{},
	}
}

// Check vérifie chaque domaine une fois. Une alerte part quand un certificat
// franchit un seuil : une seule par seuil, et le compte repart à zéro quand le
// certificat est renouvelé. Il renvoie les alertes envoyées.
func (w *Watcher) Check(ctx context.Context) []Alert {
	hosts, err := w.hosts(ctx)
	if err != nil {
		w.logger.Warn().Err(err).Msg("liste des domaines illisible, certificats non vérifiés")
		return nil
	}
	sort.Strings(hosts)
	now := w.now()

	var reasons map[string]string
	var sent []Alert
	var shortest time.Duration
	for _, host := range hosts {
		v, err := w.probe.Validity(ctx, host)
		if ctx.Err() != nil {
			return sent
		}
		if err != nil {
			if w.startsFailing(host) {
				if reasons == nil {
					reasons = w.reasons(ctx, now)
				}
				w.logUnreadable(host, err, reasons[host])
			}
			continue
		}
		w.readable(host)
		if d := v.Lifetime(); shortest == 0 || d < shortest {
			shortest = d
		}
		level := LevelAt(now, v)
		if !w.crossed(host, level) {
			continue
		}
		if reasons == nil {
			reasons = w.reasons(ctx, now)
		}
		a := Alert{Host: host, NotAfter: v.NotAfter, Level: level, Reason: reasons[host], now: now}
		w.notify.Notify(ctx, a)
		sent = append(sent, a)
	}
	w.forget(hosts)
	w.mu.Lock()
	w.shortest = shortest
	w.mu.Unlock()
	return sent
}

// next est l'écart jusqu'à la vérification suivante : un jour, ou un trentième
// du plus court certificat lu s'il est plus petit, jamais moins d'une heure.
func (w *Watcher) next() time.Duration {
	w.mu.Lock()
	shortest := w.shortest
	w.mu.Unlock()
	d := w.interval
	if shortest > 0 && shortest/UrgentShare < d {
		d = max(shortest/UrgentShare, w.minGap)
	}
	return d
}

// startsFailing note que la lecture échoue pour host, et dit si c'est nouveau :
// on ne journalise qu'au changement d'état. Un Caddy arrêté relève de l'alerte
// de panne (#169), pas de celle-ci.
func (w *Watcher) startsFailing(host string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failing[host] {
		return false
	}
	w.failing[host] = true
	return true
}

// logUnreadable journalise une lecture impossible. Le cas le plus courant est
// un premier certificat jamais obtenu, par exemple un DNS qui ne pointe pas
// encore vers le serveur : Caddy en a laissé la raison dans ses journaux.
func (w *Watcher) logUnreadable(host string, err error, reason string) {
	ev := w.logger.Warn().Err(err).Str("domaine", host)
	if reason != "" {
		ev = ev.Str("raison", reason)
	}
	ev.Msg("certificat illisible")
}

// readable note que la lecture réussit de nouveau pour host.
func (w *Watcher) readable(host string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failing[host] {
		w.logger.Info().Str("domaine", host).Msg("certificat de nouveau lisible")
		delete(w.failing, host)
	}
}

// crossed dit si level dépasse le dernier seuil signalé pour host, et le note.
func (w *Watcher) crossed(host string, level Level) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if level == OK {
		delete(w.notified, host)
		return false
	}
	if level <= w.notified[host] {
		return false
	}
	w.notified[host] = level
	return true
}

// forget oublie les domaines qui ne sont plus servis.
func (w *Watcher) forget(hosts []string) {
	keep := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		keep[h] = true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for h := range w.notified {
		if !keep[h] {
			delete(w.notified, h)
		}
	}
	for h := range w.failing {
		if !keep[h] {
			delete(w.failing, h)
		}
	}
}

// reasons lit les échecs des 30 derniers jours, la période où Caddy essaie de
// renouveler. Une erreur laisse l'alerte partir sans raison.
func (w *Watcher) reasons(ctx context.Context, now time.Time) map[string]string {
	if w.failures == nil {
		return map[string]string{}
	}
	r, err := w.failures.Failures(ctx, now.Add(-30*24*time.Hour))
	if err != nil {
		w.logger.Warn().Err(err).Msg("journaux de Caddy illisibles, alerte sans raison")
		return map[string]string{}
	}
	return r
}

// Start vérifie une minute après le démarrage, puis à l'écart donné par next, jusqu'à
// Shutdown. Il bloque, comme les autres tâches de fond du serveur.
func (w *Watcher) Start() error {
	ctx, cancel := context.WithCancel(context.Background())
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		cancel()
		return nil
	}
	w.cancel, w.done = cancel, make(chan struct{})
	done := w.done
	w.mu.Unlock()
	defer close(done)

	timer := time.NewTimer(w.first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			w.Check(ctx)
			timer.Reset(w.next())
		}
	}
}

// Shutdown arrête les vérifications ; celle en cours est annulée.
func (w *Watcher) Shutdown(ctx context.Context) error {
	w.mu.Lock()
	cancel, done := w.cancel, w.done
	w.stopped = true
	w.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TLSProbe lit le certificat que Caddy sert pour un nom, par une poignée de
// main TLS sur son port HTTPS.
type TLSProbe struct {
	Address string // hôte:port de Caddy, vu du serveur
	Timeout time.Duration
}

// ErrNoCertificate indique que Caddy n'a servi aucun certificat pour ce nom.
var ErrNoCertificate = errors.New("aucun certificat servi pour ce nom")

// Validity renvoie la période de validité du certificat servi pour host.
func (p TLSProbe) Validity(ctx context.Context, host string) (Validity, error) {
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	d := tls.Dialer{
		NetDialer: &net.Dialer{Timeout: timeout},
		Config: &tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
			// On lit la date du certificat, on ne lui confie rien : un
			// certificat expiré ou d'une autorité interne doit rester lisible.
			InsecureSkipVerify: true, //nolint:gosec // lecture de la date seulement, aucune donnée envoyée
		},
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := d.DialContext(ctx, "tcp", p.Address)
	if err != nil {
		return Validity{}, err
	}
	defer func() { _ = conn.Close() }()
	certs := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return Validity{}, ErrNoCertificate
	}
	leaf := certs[0]
	// Sans certificat pour ce nom, Caddy peut en servir un autre : sa date ne
	// dirait rien de ce domaine.
	if err := leaf.VerifyHostname(host); err != nil {
		return Validity{}, fmt.Errorf("%w : %v", ErrNoCertificate, err)
	}
	return Validity{NotBefore: leaf.NotBefore, NotAfter: leaf.NotAfter}, nil
}

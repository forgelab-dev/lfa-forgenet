package telemetry

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// Sender livre les messages au point de collecte ; Client le fait en HTTPS.
type Sender interface {
	Endpoint() string
	Ping(ctx context.Context, m Message) error
	Forget(ctx context.Context, installID string) error
}

const (
	// interval sépare deux envois, et deux essais après un échec : un échec
	// est ignoré jusqu'au lendemain (ADR-0017).
	interval = 24 * time.Hour
	// tick est le pas auquel le service regarde si un envoi est dû.
	tick = time.Hour
)

// Status est l'état de la télémétrie, tel que Réglages l'affiche.
type Status struct {
	Enabled    bool
	InstallID  string // vide si désactivée
	EnabledAt  time.Time
	LastSentAt *time.Time
	// Endpoint est l'adresse qui reçoit le message.
	Endpoint string
	// Preview est le message exact qui part ; son ID est vide tant que la
	// télémétrie est désactivée, puisqu'il est tiré à l'activation.
	Preview Message
}

// Service active, désactive et envoie la télémétrie. Il ne lit le réglage
// qu'en base, à chaque envoi : une désactivation, depuis Réglages ou la ligne
// de commande, vaut tout de suite.
type Service struct {
	store   store.TelemetryStore
	sender  Sender
	auditor audit.Auditor
	logger  zerolog.Logger
	now     func() time.Time
	// firstDelay est l'attente avant le premier regard, tirée au hasard : les
	// serveurs démarrés ensemble n'envoient pas ensemble.
	firstDelay time.Duration

	// mu sérialise l'envoi et la désactivation : un message parti juste
	// après la demande d'effacement recréerait l'identifiant côté collecte.
	mu          sync.Mutex
	lastAttempt time.Time
	lastID      string

	life    sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
	stopped bool
}

// NewService prépare le service.
func NewService(st store.TelemetryStore, sender Sender, auditor audit.Auditor, logger zerolog.Logger) *Service {
	return &Service{
		store: st, sender: sender, auditor: auditor,
		logger:     logger.With().Str("component", "telemetry").Logger(),
		now:        time.Now,
		firstDelay: time.Minute + rand.N(tick), //nolint:gosec // G404 : étale les envois, ne protège rien
	}
}

// Status renvoie l'état de la télémétrie.
func (s *Service) Status(ctx context.Context) (Status, error) {
	st := Status{Endpoint: s.sender.Endpoint(), Preview: NewMessage("")}
	t, err := s.store.GetTelemetry(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return st, nil
	}
	if err != nil {
		return Status{}, err
	}
	st.Enabled, st.InstallID, st.EnabledAt, st.LastSentAt = true, t.InstallID, t.EnabledAt, t.LastSentAt
	st.Preview = NewMessage(t.InstallID)
	return st, nil
}

// Enable active la télémétrie et tire l'identifiant ; déjà activée, rien ne
// change. Le compte du contexte est noté au journal d'audit.
func (s *Service) Enable(ctx context.Context) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := NewInstallID()
	if err != nil {
		return Status{}, err
	}
	created, err := s.store.EnableTelemetry(ctx, &store.Telemetry{
		InstallID: id, EnabledBy: audit.UserIDFromContext(ctx), EnabledAt: s.now().UTC(),
	})
	if err != nil {
		return Status{}, err
	}
	if created {
		_ = s.auditor.Log(ctx, "telemetry.enable", "telemetry", auditBy(ctx))
		s.logger.Info().Msg("télémétrie activée")
	}
	return s.Status(ctx)
}

// Disable désactive la télémétrie : l'identifiant est effacé en base, puis
// un dernier message demande son effacement côté collecte. Forgotten dit si
// le point de collecte l'a accepté ; un échec n'empêche pas la
// désactivation, qui vaut dès l'effacement en base.
func (s *Service) Disable(ctx context.Context) (forgotten bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.store.DisableTelemetry(ctx)
	if err != nil || id == "" {
		return false, err
	}
	_ = s.auditor.Log(ctx, "telemetry.disable", "telemetry", auditBy(ctx))
	s.logger.Info().Msg("télémétrie désactivée")

	// La requête qui a désactivé peut s'arrêter avant la réponse du point de
	// collecte : la demande d'effacement va quand même au bout.
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), requestTimeout)
	defer cancel()
	if err := s.sender.Forget(fctx, id); err != nil {
		s.logger.Warn().Err(err).Msg("demande d'effacement de la télémétrie non reçue ; l'identifiant s'effacera après 90 jours sans message")
		return false, nil
	}
	return true, nil
}

// SendIfDue envoie le message quotidien s'il est dû : télémétrie activée,
// aucun envoi réussi ni essai depuis 24 h. Un échec est ignoré jusqu'au
// lendemain, sans nouvel essai.
func (s *Service) SendIfDue(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.store.GetTelemetry(ctx)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.logger.Warn().Err(err).Msg("lecture du réglage de télémétrie impossible")
		}
		return
	}
	now := s.now()
	if t.LastSentAt != nil && now.Sub(*t.LastSentAt) < interval {
		return
	}
	if s.lastID == t.InstallID && now.Sub(s.lastAttempt) < interval {
		return
	}
	s.lastAttempt, s.lastID = now, t.InstallID

	pctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	if err := s.sender.Ping(pctx, NewMessage(t.InstallID)); err != nil {
		// Un serveur hors ligne ou derrière un pare-feu ne doit rien
		// remarquer : pas d'avertissement, pas de nouvel essai.
		s.logger.Debug().Err(err).Msg("message de télémétrie non envoyé ; prochain essai demain")
		return
	}
	if err := s.store.MarkTelemetrySent(ctx, t.InstallID, now.UTC()); err != nil {
		s.logger.Warn().Err(err).Msg("envoi de télémétrie non noté")
	}
}

// Start regarde chaque heure si l'envoi quotidien est dû, jusqu'à Shutdown.
// L'heure d'envoi vient de l'activation et de l'attente tirée au hasard au
// démarrage : les installations n'envoient pas toutes à la même heure. Il
// bloque, comme les autres tâches de fond du serveur.
func (s *Service) Start() error {
	ctx, cancel := context.WithCancel(context.Background())
	s.life.Lock()
	if s.stopped {
		s.life.Unlock()
		cancel()
		return nil
	}
	s.cancel, s.done = cancel, make(chan struct{})
	done := s.done
	s.life.Unlock()
	defer close(done)

	timer := time.NewTimer(s.firstDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			s.SendIfDue(ctx)
			timer.Reset(tick)
		}
	}
}

// Shutdown arrête les envois ; un envoi en cours est annulé.
func (s *Service) Shutdown(ctx context.Context) error {
	s.life.Lock()
	cancel, done := s.cancel, s.done
	s.stopped = true
	s.life.Unlock()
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

// auditBy note qui a agi : un compte du dashboard, sinon la ligne de
// commande du serveur (install.sh), où aucun compte n'agit.
func auditBy(ctx context.Context) map[string]any {
	if audit.UserIDFromContext(ctx) != "" {
		return nil
	}
	return map[string]any{"by": "server"}
}

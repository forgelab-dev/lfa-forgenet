package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
)

// errTelemetryUsage rappelle la syntaxe de « forgenet-server telemetry ».
//
// install.sh pose la question de la télémétrie et lance « telemetry on »
// quand l'administrateur accepte (ADR-0017) ; la page Réglages fait la même
// chose depuis le dashboard.
var errTelemetryUsage = errors.New("usage :\n" +
	"  forgenet-server telemetry status|on|off [--config FICHIER]")

// runTelemetry traite la sous-commande « telemetry ».
func runTelemetry(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errTelemetryUsage
	}
	action := args[0]
	switch action {
	case "status", "on", "off":
	default:
		return errTelemetryUsage
	}
	flags := flag.NewFlagSet("forgenet-server telemetry "+action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var configPath string
	flags.StringVar(&configPath, "config", "", "Chemin vers le fichier de configuration (YAML)")
	if err := flags.Parse(args[1:]); err != nil {
		return fmt.Errorf("%w ; %w", err, errTelemetryUsage)
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	db, err := sqlite.Open(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("base de données : %w", err)
	}
	defer func() { _ = db.Close() }()
	client, err := telemetry.NewClient(cfg.Telemetry.Endpoint, nil)
	if err != nil {
		return err
	}
	// Aucun compte n'agit sur la machine du serveur : le journal d'audit le
	// note comme une action du serveur.
	svc := telemetry.NewService(db.Telemetry(), client, audit.NewAuditor(db.Audit(), zerolog.Nop()), zerolog.Nop())

	switch action {
	case "on":
		st, err := svc.Enable(ctx)
		if err != nil {
			return err
		}
		return printTelemetry(stdout, "Télémétrie activée.", st)
	case "off":
		forgotten, err := svc.Disable(ctx)
		if err != nil {
			return err
		}
		msg := "Télémétrie désactivée : plus rien ne part, et l'identifiant est effacé du serveur."
		if forgotten {
			msg += "\nLe point de collecte a reçu la demande d'effacement."
		} else {
			msg += "\nLe point de collecte n'a pas reçu de demande d'effacement (injoignable, ou rien à effacer) :" +
				"\nun identifiant silencieux y est effacé après 90 jours."
		}
		_, err = fmt.Fprintln(stdout, msg)
		return err
	default:
		st, err := svc.Status(ctx)
		if err != nil {
			return err
		}
		if !st.Enabled {
			_, err = fmt.Fprintln(stdout, "Télémétrie désactivée : rien ne part.")
			return err
		}
		return printTelemetry(stdout, "Télémétrie activée.", st)
	}
}

// printTelemetry montre le message exact et son destinataire.
func printTelemetry(stdout io.Writer, head string, st telemetry.Status) error {
	raw, err := json.Marshal(st.Preview)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%s Une fois par jour, ce message part vers %s :\n%s\n", head, st.Endpoint, raw)
	return err
}

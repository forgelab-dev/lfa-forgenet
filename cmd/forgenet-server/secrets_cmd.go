package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/sealed"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
)

// errSecretsUsage rappelle la syntaxe de « forgenet-server secrets ».
//
// « secrets rotate » est lancé par install.sh (--rotate-secret-key), serveur
// arrêté, dans un conteneur jetable de l'image en place : il ne lit que la
// base, pas la configuration complète du serveur.
var errSecretsUsage = errors.New("usage :\n" +
	"  forgenet-server secrets rotate [--database FICHIER]\n" +
	"    lit l'ancienne clé puis la nouvelle sur l'entrée standard, une par ligne")

// runSecrets traite la sous-commande « secrets ».
func runSecrets(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "rotate" {
		return errSecretsUsage
	}
	flags := flag.NewFlagSet("forgenet-server secrets rotate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dbPath := os.Getenv("FORGENET_DATABASE_PATH")
	if dbPath == "" {
		dbPath = config.DefaultDatabasePath
	}
	flags.StringVar(&dbPath, "database", dbPath, "Base SQLite de ForgeNet")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		return errSecretsUsage
	}
	oldKey, newKey, err := readKeys(stdin)
	if err != nil {
		return err
	}
	oldBox, err := sealed.NewBox(oldKey)
	if err != nil {
		return err
	}
	newBox, err := sealed.NewBox(newKey)
	if err != nil {
		return err
	}

	db, err := sqlite.Open(ctx, config.DatabaseConfig{Path: dbPath, BusyTimeout: config.DefaultDatabaseBusyTimeout, MaxOpenConns: 1, MaxIdleConns: 1})
	if err != nil {
		return fmt.Errorf("base de données : %w", err)
	}
	defer func() { _ = db.Close() }()

	kept := 0
	count, err := db.Secrets().ResealSecrets(ctx, func(purpose string, ct []byte) ([]byte, error) {
		plain, err := oldBox.Open(purpose, ct)
		if err == nil {
			return newBox.Seal(purpose, plain)
		}
		// Déjà chiffré avec la nouvelle clé : une rotation interrompue après
		// son écriture, que install.sh reprend. Le chiffré reste tel quel.
		if _, errNew := newBox.Open(purpose, ct); errNew == nil {
			kept++
			return ct, nil
		}
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("rotation abandonnée, aucun secret n'a changé : %w", err)
	}
	// Aucun compte n'agit sur la machine du serveur.
	_ = audit.NewAuditor(db.Audit(), zerolog.Nop()).Log(ctx, "secrets.rotate", "secrets:key",
		map[string]any{"rechiffres": count - kept, "deja_a_jour": kept, "by": "server"})
	_, err = fmt.Fprintf(stdout, "Clé des secrets changée : %d secret(s) rechiffré(s)", count-kept)
	if err == nil && kept > 0 {
		_, err = fmt.Fprintf(stdout, ", %d déjà chiffré(s) avec la nouvelle clé", kept)
	}
	if err == nil {
		_, err = fmt.Fprintln(stdout, ".")
	}
	return err
}

// readKeys lit les deux clés sur l'entrée standard : elles ne passent ni par
// les arguments ni par l'environnement, que ps et docker inspect affichent.
// Le message d'erreur ne cite jamais une clé.
func readKeys(stdin io.Reader) (oldKey, newKey []byte, err error) {
	scanner := bufio.NewScanner(stdin)
	var lines []string
	for scanner.Scan() && len(lines) < 2 {
		lines = append(lines, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("lecture des clés : %w", err)
	}
	if len(lines) != 2 {
		return nil, nil, errors.New("deux clés attendues sur l'entrée standard : l'ancienne, puis la nouvelle")
	}
	if oldKey, err = sealed.ParseKey(lines[0]); err != nil {
		return nil, nil, fmt.Errorf("ancienne clé : %w", err)
	}
	if newKey, err = sealed.ParseKey(lines[1]); err != nil {
		return nil, nil, fmt.Errorf("nouvelle clé : %w", err)
	}
	if lines[0] == lines[1] {
		return nil, nil, errors.New("la nouvelle clé est identique à l'ancienne")
	}
	return oldKey, newKey, nil
}

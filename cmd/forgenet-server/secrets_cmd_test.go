package main_test

import (
	"context"
	"encoding/hex"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/sealed"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
)

// Trois clés de test, en hexadécimal comme dans .env.
var (
	oldKeyHex   = strings.Repeat("a1", 32)
	newKeyHex   = strings.Repeat("b2", 32)
	otherKeyHex = strings.Repeat("c3", 32)
)

func boxOf(t *testing.T, keyHex string) *sealed.Box {
	t.Helper()
	key, err := hex.DecodeString(keyHex)
	require.NoError(t, err)
	box, err := sealed.NewBox(key)
	require.NoError(t, err)
	return box
}

// secretsDB : une base avec le mot de passe du relais et les valeurs d'une
// installation, chiffrés avec keyHex.
func secretsDB(t *testing.T, keyHex string) string {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "forgenet.db")
	db, err := sqlite.Open(ctx, config.DatabaseConfig{Path: path, BusyTimeout: time.Second})
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	box := boxOf(t, keyHex)
	password, err := box.Seal(store.SealedMailPassword, []byte("mot-de-passe-du-relais"))
	require.NoError(t, err)
	require.NoError(t, db.MailSettings().SaveMailSettings(ctx, &store.MailSettings{
		Host: "smtp.exemple.org", Port: 587, TLS: "starttls", Username: "u", PasswordSealed: password, From: "f@exemple.org",
	}))
	variables, err := box.Seal(store.SealedDeploymentVariables, []byte(`{"POSTGRES_PASSWORD":"secret"}`))
	require.NoError(t, err)
	require.NoError(t, db.Deployments().CreateDeployment(ctx, &store.Deployment{
		ID: "d1", ProjectID: "pg", SourceType: store.SourceCompose, SourceContent: "services: {}",
		TargetEnv: "production", TriggeredBy: "user:u1", VariablesSealed: variables,
	}))
	return path
}

// opens dit si keyHex ouvre les deux secrets de la base.
func opens(t *testing.T, path, keyHex string) bool {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, config.DatabaseConfig{Path: path, BusyTimeout: time.Second})
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	box := boxOf(t, keyHex)
	m, err := db.MailSettings().GetMailSettings(ctx)
	require.NoError(t, err)
	d, err := db.Deployments().GetDeployment(ctx, "d1")
	require.NoError(t, err)
	password, errMail := box.Open(store.SealedMailPassword, m.PasswordSealed)
	variables, errVars := box.Open(store.SealedDeploymentVariables, d.VariablesSealed)
	if errMail != nil || errVars != nil {
		return false
	}
	return string(password) == "mot-de-passe-du-relais" && string(variables) == `{"POSTGRES_PASSWORD":"secret"}`
}

func rotate(t *testing.T, path, stdin string) (string, int) {
	t.Helper()
	cmd := exec.Command(binPath, "secrets", "rotate", "--database", path)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	return string(out), exitCode(t, err)
}

func TestSecretsRotate(t *testing.T) {
	path := secretsDB(t, oldKeyHex)

	out, code := rotate(t, path, oldKeyHex+"\n"+newKeyHex+"\n")
	require.Equal(t, 0, code, out)
	assert.Contains(t, out, "2 secret(s) rechiffré(s)")
	assert.NotContains(t, out, oldKeyHex, "aucune clé dans la sortie")
	assert.NotContains(t, out, newKeyHex, "aucune clé dans la sortie")
	assert.True(t, opens(t, path, newKeyHex), "la nouvelle clé ouvre tout")
	assert.False(t, opens(t, path, oldKeyHex), "l'ancienne n'ouvre plus rien")

	// install.sh reprend une rotation interrompue après son écriture : les
	// secrets déjà rechiffrés restent tels quels.
	out, code = rotate(t, path, oldKeyHex+"\n"+newKeyHex+"\n")
	require.Equal(t, 0, code, out)
	assert.Contains(t, out, "0 secret(s) rechiffré(s), 2 déjà chiffré(s) avec la nouvelle clé")
	assert.True(t, opens(t, path, newKeyHex))
}

// Un secret qu'aucune des deux clés n'ouvre : la rotation s'arrête et rien ne
// change, pour ne jamais rendre illisible ce qui l'était encore.
func TestSecretsRotate_SecretIllisible(t *testing.T) {
	path := secretsDB(t, otherKeyHex)

	out, code := rotate(t, path, oldKeyHex+"\n"+newKeyHex+"\n")
	assert.Equal(t, 1, code, out)
	assert.Contains(t, out, "aucun secret n'a changé")
	assert.NotContains(t, out, oldKeyHex)
	assert.True(t, opens(t, path, otherKeyHex), "les secrets sont intacts")
}

func TestSecretsRotate_Refus(t *testing.T) {
	path := secretsDB(t, oldKeyHex)
	cases := map[string]string{
		"une seule clé":      oldKeyHex + "\n",
		"rien":               "",
		"clé trop courte":    oldKeyHex + "\nabcd\n",
		"deux fois la même":  oldKeyHex + "\n" + oldKeyHex + "\n",
		"ancienne illisible": "pas-une-cle\n" + newKeyHex + "\n",
	}
	for name, stdin := range cases {
		t.Run(name, func(t *testing.T) {
			out, code := rotate(t, path, stdin)
			assert.Equal(t, 1, code, out)
			assert.NotContains(t, out, newKeyHex)
			assert.True(t, opens(t, path, oldKeyHex), "rien n'a changé")
		})
	}

	cmd := exec.Command(binPath, "secrets")
	out, err := cmd.CombinedOutput()
	assert.Equal(t, 1, exitCode(t, err))
	assert.Contains(t, string(out), "forgenet-server secrets rotate")
}

package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
)

// secretsFixture : le mot de passe du relais et deux déploiements avec des
// valeurs chiffrées, plus un sans valeur.
func secretsFixture(t *testing.T) store.Store {
	t.Helper()
	ctx := context.Background()
	st := newTestStore(t)
	require.NoError(t, st.MailSettings().SaveMailSettings(ctx, &store.MailSettings{
		Host: "smtp.exemple.org", Port: 587, TLS: "starttls", Username: "u", PasswordSealed: []byte("ancien:mot-de-passe"),
		From: "f@exemple.org", UpdatedBy: "user:u1",
	}))
	for _, id := range []string{"d1", "d2"} {
		d := newDeployment(id, "p-"+id)
		d.VariablesSealed = []byte("ancien:valeurs-" + id)
		require.NoError(t, st.Deployments().CreateDeployment(ctx, d))
	}
	require.NoError(t, st.Deployments().CreateDeployment(ctx, newDeployment("d3", "p-d3")))
	return st
}

func TestSecrets_ResealSecrets(t *testing.T) {
	ctx := context.Background()
	st := secretsFixture(t)

	var seen []string
	n, err := st.Secrets().ResealSecrets(ctx, func(purpose string, sealed []byte) ([]byte, error) {
		seen = append(seen, purpose+" "+string(sealed))
		return append([]byte("nouveau:"), sealed[len("ancien:"):]...), nil
	})
	require.NoError(t, err)
	assert.Equal(t, 3, n, "le déploiement sans valeur n'est pas compté")
	assert.Equal(t, []string{
		"mail_settings.password ancien:mot-de-passe",
		"deployment.variables ancien:valeurs-d1",
		"deployment.variables ancien:valeurs-d2",
	}, seen)

	m, err := st.MailSettings().GetMailSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, "nouveau:mot-de-passe", string(m.PasswordSealed))
	d1, err := st.Deployments().GetDeployment(ctx, "d1")
	require.NoError(t, err)
	assert.Equal(t, "nouveau:valeurs-d1", string(d1.VariablesSealed))
	d3, err := st.Deployments().GetDeployment(ctx, "d3")
	require.NoError(t, err)
	assert.Nil(t, d3.VariablesSealed)
}

// Un secret illisible au milieu : rien ne change, ni avant ni après lui.
func TestSecrets_ResealSecretsToutOuRien(t *testing.T) {
	ctx := context.Background()
	st := secretsFixture(t)
	refuse := errors.New("illisible")

	_, err := st.Secrets().ResealSecrets(ctx, func(_ string, sealed []byte) ([]byte, error) {
		if string(sealed) == "ancien:valeurs-d2" {
			return nil, refuse
		}
		return []byte("nouveau"), nil
	})
	require.ErrorIs(t, err, refuse)
	assert.Contains(t, err.Error(), "deployments.variables_sealed (d2)")

	m, err := st.MailSettings().GetMailSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ancien:mot-de-passe", string(m.PasswordSealed), "le relais, rechiffré avant l'échec, est revenu")
	d1, err := st.Deployments().GetDeployment(ctx, "d1")
	require.NoError(t, err)
	assert.Equal(t, "ancien:valeurs-d1", string(d1.VariablesSealed))
}

func TestSecrets_ResealSecretsBaseVide(t *testing.T) {
	n, err := newTestStore(t).Secrets().ResealSecrets(context.Background(), func(string, []byte) ([]byte, error) {
		t.Fatal("aucun secret à rechiffrer")
		return nil, nil
	})
	require.NoError(t, err)
	assert.Zero(t, n)
}

// Toute colonne *_sealed du schéma doit être dans store.SealedColumns : sinon
// la rotation de la clé la laisserait illisible.
func TestSecrets_ToutesLesColonnesChiffreesSontConnues(t *testing.T) {
	path := t.TempDir() + "/forgenet.db"
	st, err := sqlite.Open(context.Background(), config.DatabaseConfig{Path: path, BusyTimeout: time.Second})
	require.NoError(t, err)
	require.NoError(t, st.Close())

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	rows, err := db.Query(`SELECT m.name || '.' || p.name FROM sqlite_master m, pragma_table_info(m.name) p
		WHERE m.type = 'table' AND p.name LIKE '%\_sealed' ESCAPE '\' ORDER BY 1`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var inSchema []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		inSchema = append(inSchema, name)
	}
	require.NoError(t, rows.Err())

	var known []string
	for _, c := range store.SealedColumns {
		known = append(known, c.Table+"."+c.Column)
	}
	sort.Strings(known)
	assert.Equal(t, known, inSchema)
}

package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

const (
	firstInstallID  = "3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42"
	secondInstallID = "0123456789abcdef0123456789abcdef"
)

func TestTelemetry_EnableGetDisable(t *testing.T) {
	ctx := context.Background()
	ts := newTestStore(t).Telemetry()

	_, err := ts.GetTelemetry(ctx)
	require.ErrorIs(t, err, store.ErrNotFound, "désactivée tant que personne ne l'a activée")
	gone, err := ts.DisableTelemetry(ctx)
	require.NoError(t, err)
	assert.Empty(t, gone, "rien à effacer")

	created, err := ts.EnableTelemetry(ctx, &store.Telemetry{InstallID: firstInstallID, EnabledBy: "usr_admin"})
	require.NoError(t, err)
	assert.True(t, created)
	got, err := ts.GetTelemetry(ctx)
	require.NoError(t, err)
	assert.Equal(t, firstInstallID, got.InstallID)
	assert.Equal(t, "usr_admin", got.EnabledBy)
	assert.False(t, got.EnabledAt.IsZero())
	assert.Nil(t, got.LastSentAt, "rien envoyé encore")

	// Une seconde activation garde l'identifiant en place.
	created, err = ts.EnableTelemetry(ctx, &store.Telemetry{InstallID: secondInstallID, EnabledBy: "usr_autre"})
	require.NoError(t, err)
	assert.False(t, created)
	got, err = ts.GetTelemetry(ctx)
	require.NoError(t, err)
	assert.Equal(t, firstInstallID, got.InstallID)

	gone, err = ts.DisableTelemetry(ctx)
	require.NoError(t, err)
	assert.Equal(t, firstInstallID, gone, "la désactivation rend l'identifiant effacé")
	_, err = ts.GetTelemetry(ctx)
	require.ErrorIs(t, err, store.ErrNotFound, "l'identifiant ne reste pas en base")
}

func TestTelemetry_MarkSent(t *testing.T) {
	ctx := context.Background()
	ts := newTestStore(t).Telemetry()
	_, err := ts.EnableTelemetry(ctx, &store.Telemetry{InstallID: firstInstallID, EnabledBy: "usr_admin"})
	require.NoError(t, err)

	at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	require.NoError(t, ts.MarkTelemetrySent(ctx, firstInstallID, at))
	got, err := ts.GetTelemetry(ctx)
	require.NoError(t, err)
	require.NotNil(t, got.LastSentAt)
	assert.True(t, at.Equal(*got.LastSentAt))

	// Un envoi parti avant une désactivation suivie d'une réactivation ne
	// marque pas le nouvel identifiant.
	_, err = ts.DisableTelemetry(ctx)
	require.NoError(t, err)
	_, err = ts.EnableTelemetry(ctx, &store.Telemetry{InstallID: secondInstallID, EnabledBy: "usr_admin"})
	require.NoError(t, err)
	require.NoError(t, ts.MarkTelemetrySent(ctx, firstInstallID, at.Add(time.Hour)))
	got, err = ts.GetTelemetry(ctx)
	require.NoError(t, err)
	assert.Nil(t, got.LastSentAt)
}

func TestTelemetry_RejectsMalformedID(t *testing.T) {
	ctx := context.Background()
	ts := newTestStore(t).Telemetry()
	_, err := ts.EnableTelemetry(ctx, &store.Telemetry{InstallID: "court", EnabledBy: "usr_admin"})
	require.Error(t, err, "la base refuse un identifiant qui n'a pas 32 caractères")
}

package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

func TestBackups_AppPauses(t *testing.T) {
	ctx := context.Background()
	backups := newTestStore(t).Backups()

	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	p := &store.AppPause{ProjectID: "boutique", Containers: []string{"c-web", "c-db"}, PausedAt: at, Deadline: at.Add(time.Minute)}
	require.NoError(t, backups.CreateAppPause(ctx, p))
	require.ErrorIs(t, backups.CreateAppPause(ctx, p), store.ErrConflict, "une application n'est figée qu'une fois à la fois")
	require.NoError(t, backups.CreateAppPause(ctx, &store.AppPause{
		ProjectID: "wiki", Containers: []string{"c-wiki"}, PausedAt: at.Add(time.Second), Deadline: at.Add(time.Minute),
	}))

	got, err := backups.ListAppPauses(ctx)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "boutique", got[0].ProjectID)
	assert.Equal(t, []string{"c-web", "c-db"}, got[0].Containers, "l'ordre des conteneurs est gardé")
	assert.True(t, at.Equal(got[0].PausedAt))
	assert.True(t, at.Add(time.Minute).Equal(got[0].Deadline))

	require.NoError(t, backups.DeleteAppPause(ctx, "boutique"))
	require.ErrorIs(t, backups.DeleteAppPause(ctx, "boutique"), store.ErrNotFound)
	got, err = backups.ListAppPauses(ctx)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "wiki", got[0].ProjectID)
}

func TestBackups_Settings(t *testing.T) {
	ctx := context.Background()
	backups := newTestStore(t).Backups()

	_, err := backups.GetBackupSettings(ctx, "boutique")
	require.ErrorIs(t, err, store.ErrNotFound, "sans réglage, la valeur par défaut s'applique")

	require.NoError(t, backups.SaveBackupSettings(ctx, &store.BackupSettings{ProjectID: "boutique", PauseLimit: 90 * time.Second, UpdatedBy: "user:usr_1"}))
	require.NoError(t, backups.SaveBackupSettings(ctx, &store.BackupSettings{ProjectID: "boutique", PauseLimit: 2 * time.Minute, UpdatedBy: "user:usr_2"}))
	got, err := backups.GetBackupSettings(ctx, "boutique")
	require.NoError(t, err)
	assert.Equal(t, 2*time.Minute, got.PauseLimit)
	assert.Equal(t, "user:usr_2", got.UpdatedBy)
	assert.False(t, got.UpdatedAt.IsZero())

	for name, d := range map[string]time.Duration{
		"trop courte": 4 * time.Second,
		"trop longue": 11 * time.Minute,
		"non entière": 1500 * time.Millisecond,
		"nulle":       0,
	} {
		t.Run(name, func(t *testing.T) {
			err := backups.SaveBackupSettings(ctx, &store.BackupSettings{ProjectID: "wiki", PauseLimit: d, UpdatedBy: "user:usr_1"})
			require.Error(t, err)
		})
	}
	_, err = backups.GetBackupSettings(ctx, "wiki")
	require.ErrorIs(t, err, store.ErrNotFound, "un réglage refusé n'est pas écrit")
}

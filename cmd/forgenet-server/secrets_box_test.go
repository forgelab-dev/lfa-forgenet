package main

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/sealed"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

// Pendant la rotation, le serveur lit avec la nouvelle clé et l'ancienne.
func TestSecretBox_ClePrecedente(t *testing.T) {
	ct, err := oldBox(t).Seal(store.SealedMailPassword, []byte("secret"))
	require.NoError(t, err)

	both, err := secretBox(&config.Config{Secrets: config.SecretsConfig{Key: strings.Repeat("b2", 32), PreviousKey: strings.Repeat("a1", 32)}})
	require.NoError(t, err)
	plain, err := both.Open(store.SealedMailPassword, ct)
	require.NoError(t, err)
	assert.True(t, bytes.Equal([]byte("secret"), plain))

	only, err := secretBox(&config.Config{Secrets: config.SecretsConfig{Key: strings.Repeat("b2", 32)}})
	require.NoError(t, err)
	_, err = only.Open(store.SealedMailPassword, ct)
	require.ErrorIs(t, err, sealed.ErrUnreadable)
}

func oldBox(t *testing.T) *sealed.Box {
	t.Helper()
	key, err := hex.DecodeString(strings.Repeat("a1", 32))
	require.NoError(t, err)
	box, err := sealed.NewBox(key)
	require.NoError(t, err)
	return box
}

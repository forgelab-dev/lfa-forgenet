package telemetry_test

import (
	"encoding/json"
	"regexp"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
	"github.com/forgelab-dev/lfa-forgenet/internal/version"
)

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// keysOf rend le JSON envoyé tel que le point de collecte le lit.
func keysOf(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	return got
}

// L'ADR-0017 promet que le message ne contient que ces quatre champs : ce
// test échoue dès qu'on en ajoute un.
func TestMessage_HoldsOnlyTheFourFields(t *testing.T) {
	id, err := telemetry.NewInstallID()
	require.NoError(t, err)

	assert.Equal(t, map[string]any{
		"schema":  float64(1),
		"id":      id,
		"version": version.Version,
		"arch":    runtime.GOARCH,
	}, keysOf(t, telemetry.NewMessage(id)))
}

func TestForgetMessage_HoldsOnlySchemaAndID(t *testing.T) {
	id, err := telemetry.NewInstallID()
	require.NoError(t, err)

	assert.Equal(t, map[string]any{"schema": float64(1), "id": id}, keysOf(t, telemetry.NewForgetMessage(id)))
}

func TestNewInstallID_IsRandomHex(t *testing.T) {
	first, err := telemetry.NewInstallID()
	require.NoError(t, err)
	second, err := telemetry.NewInstallID()
	require.NoError(t, err)

	assert.Regexp(t, hex32, first, "16 octets en hexadécimal")
	assert.NotEqual(t, first, second, "tiré au hasard à chaque activation")
	assert.True(t, telemetry.ValidInstallID(first))
	for _, bad := range []string{"", "court", "3F6C0B0E9A1D4C2F8E5B7A6D1C0E9F42", "3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f4z"} {
		assert.False(t, telemetry.ValidInstallID(bad), bad)
	}
}

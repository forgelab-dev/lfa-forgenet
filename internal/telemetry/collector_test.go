package telemetry_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
)

// Les exemples que le point de collecte (deploy/telemetrie) accepte : ses
// tests rejouent le même fichier.
func acceptedMessages(t *testing.T) map[string]map[string]any {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/telemetrie/messages.json")
	require.NoError(t, err)
	var file struct {
		Accepted []struct {
			Method string         `json:"method"`
			Body   map[string]any `json:"body"`
		} `json:"accepted"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	byMethod := map[string]map[string]any{}
	for _, m := range file.Accepted {
		byMethod[m.Method] = m.Body
	}
	return byMethod
}

// Un message que le serveur enverrait sous une autre forme que celle attendue
// par la collecte serait refusé sans que personne ne le remarque : les échecs
// d'envoi sont ignorés (ADR-0017).
func TestClient_SendsWhatTheCollectorAccepts(t *testing.T) {
	want := acceptedMessages(t)
	srv, got := collector(t, http.StatusNoContent)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	ping := telemetry.NewMessage(testID)
	ping.Version, ping.Arch = "0.17.0", "amd64"
	require.NoError(t, client.Ping(context.Background(), ping))
	require.NoError(t, client.Forget(context.Background(), testID))

	require.Len(t, *got, 2)
	for _, req := range *got {
		assert.Equal(t, want[req.Method], req.Body, req.Method)
	}
}

// Un corps sans taille annoncée peut se perdre en route, surtout avec DELETE :
// le client l'annonce toujours, et reste sous la limite de la collecte (1 Kio).
func TestClient_AnnouncesTheBodySize(t *testing.T) {
	var sizes []int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sizes = append(sizes, r.ContentLength)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	require.NoError(t, client.Ping(context.Background(), telemetry.NewMessage(testID)))
	require.NoError(t, client.Forget(context.Background(), testID))

	require.Len(t, sizes, 2)
	for _, size := range sizes {
		assert.Positive(t, size)
		assert.LessOrEqual(t, size, int64(1024))
	}
}

// realCollector rend un client branché sur le vrai point de collecte, que
// « npm run test:client » démarre dans deploy/telemetrie. Le certificat passe
// par SSL_CERT_FILE : le client est celui du serveur, sans réglage de test.
func realCollector(t *testing.T) *telemetry.Client {
	t.Helper()
	url := os.Getenv("FORGENET_TEST_COLLECTOR_URL")
	if url == "" {
		t.Skip("FORGENET_TEST_COLLECTOR_URL absent : voir deploy/telemetrie/README.md")
	}
	client, err := telemetry.NewClient(url, nil)
	require.NoError(t, err)
	return client
}

func TestRealCollector_Ping(t *testing.T) {
	require.NoError(t, realCollector(t).Ping(context.Background(), telemetry.NewMessage(testID)))
}

func TestRealCollector_Forget(t *testing.T) {
	require.NoError(t, realCollector(t).Forget(context.Background(), testID))
}

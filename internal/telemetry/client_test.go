package telemetry_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
)

// received est une requête vue par le faux point de collecte.
type received struct {
	Method, Path, ContentType string
	Body                      map[string]any
}

// collector démarre un faux point de collecte en HTTPS, qui répond status.
func collector(t *testing.T, status int) (*httptest.Server, *[]received) {
	t.Helper()
	var got []received
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		got = append(got, received{r.Method, r.URL.Path, r.Header.Get("Content-Type"), body})
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

const testID = "3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42"

func TestClient_PingPostsTheMessage(t *testing.T) {
	srv, got := collector(t, http.StatusNoContent)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	require.NoError(t, client.Ping(context.Background(), telemetry.NewMessage(testID)))

	require.Len(t, *got, 1)
	req := (*got)[0]
	assert.Equal(t, http.MethodPost, req.Method)
	assert.Equal(t, "/v1/ping", req.Path)
	assert.Equal(t, "application/json", req.ContentType)
	assert.Len(t, req.Body, 4)
	assert.Equal(t, testID, req.Body["id"])
}

func TestClient_ForgetSendsDeleteWithSchemaAndID(t *testing.T) {
	srv, got := collector(t, http.StatusNoContent)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	require.NoError(t, client.Forget(context.Background(), testID))

	require.Len(t, *got, 1)
	req := (*got)[0]
	assert.Equal(t, http.MethodDelete, req.Method)
	assert.Equal(t, "/v1/ping", req.Path)
	assert.Equal(t, map[string]any{"schema": float64(1), "id": testID}, req.Body)
}

func TestClient_RefusedAnswerIsAnError(t *testing.T) {
	srv, _ := collector(t, http.StatusBadRequest)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	require.ErrorContains(t, client.Ping(context.Background(), telemetry.NewMessage(testID)), "400")
}

// Une redirection pourrait mener le message en clair ou ailleurs : elle n'est
// pas suivie.
func TestClient_DoesNotFollowRedirects(t *testing.T) {
	elsewhere, got := collector(t, http.StatusNoContent)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+"/v1/ping", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)
	client, err := telemetry.NewClient(srv.URL+"/v1/ping", srv.Client())
	require.NoError(t, err)

	require.Error(t, client.Ping(context.Background(), telemetry.NewMessage(testID)))
	assert.Empty(t, *got)
}

func TestNewClient_RequiresHTTPS(t *testing.T) {
	for _, bad := range []string{"http://telemetrie.exemple.org/v1/ping", "", "https://", "ftp://exemple.org"} {
		_, err := telemetry.NewClient(bad, nil)
		require.Error(t, err, bad)
	}
}

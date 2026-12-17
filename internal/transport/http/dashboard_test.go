package http_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	transportHTTP "github.com/forgelab-dev/lfa-forgenet/internal/transport/http"
)

const indexHTML = "<!doctype html><title>ForgeNet</title>"

// dashboardDir imite un build Vite, avec à côté un fichier secret hors du
// dossier et des pièges dedans : fichiers cachés et liens qui en sortent.
func dashboardDir(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	dir := filepath.Join(base, "dist")
	files := map[string]string{
		"index.html":                    indexHTML,
		"favicon.svg":                   "<svg/>",
		"assets/index-abc123.js":        "console.log(1)",
		"assets/font-abc123.woff2":      "wOF2",
		".env":                          "SECRET=1",
		"assets/.git/config":            "[core]",
		"../secret.txt":                 "hors du dossier",
		"assets/sub/index-def456.css":   "body{}",
		"assets/.hidden-in-assets.json": "{}",
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}
	require.NoError(t, os.Symlink(filepath.Join(base, "secret.txt"), filepath.Join(dir, "evasion.txt")))
	require.NoError(t, os.Symlink(base, filepath.Join(dir, "parent")))
	return dir
}

func serveDashboard(t *testing.T, dir string) *http.ServeMux {
	t.Helper()
	h, err := transportHTTP.NewDashboardHandler(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = h.Close() })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	h.RegisterRoutes(mux)
	return mux
}

func get(mux http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestDashboard_ServesFilesAndPages(t *testing.T) {
	mux := serveDashboard(t, dashboardDir(t))

	cases := []struct {
		target, body, cache string
	}{
		{"/", indexHTML, "no-cache"},
		{"/domaines", indexHTML, "no-cache"},
		{"/conteneurs/abc/journal", indexHTML, "no-cache"},
		{"/assets", indexHTML, "no-cache"},
		{"/favicon.svg", "<svg/>", "no-cache"},
		{"/assets/index-abc123.js", "console.log(1)", "public, max-age=31536000, immutable"},
		{"/assets/sub/index-def456.css", "body{}", "public, max-age=31536000, immutable"},
	}
	for _, c := range cases {
		rec := get(mux, http.MethodGet, c.target)
		assert.Equal(t, http.StatusOK, rec.Code, c.target)
		assert.Equal(t, c.body, rec.Body.String(), c.target)
		assert.Equal(t, c.cache, rec.Header().Get("Cache-Control"), c.target)
	}

	assert.Equal(t, "font/woff2", get(mux, http.MethodGet, "/assets/font-abc123.woff2").Header().Get("Content-Type"))
	assert.Equal(t, "ok", get(mux, http.MethodGet, "/healthz").Body.String(), "les routes plus précises gardent la priorité")
	head := get(mux, http.MethodHead, "/")
	assert.Equal(t, http.StatusOK, head.Code)
	assert.Empty(t, head.Body.String())
}

func TestDashboard_NeverLeavesItsFolder(t *testing.T) {
	mux := serveDashboard(t, dashboardDir(t))

	for _, target := range []string{
		"/.env", "/assets/.git/config", "/assets/.hidden-in-assets.json",
		"/evasion.txt", "/parent/secret.txt", "/assets/manquant.js", "/index.html/x.js",
	} {
		rec := get(mux, http.MethodGet, target)
		assert.Equal(t, http.StatusNotFound, rec.Code, target)
		assert.NotContains(t, rec.Body.String(), "hors du dossier", target)
		assert.NotContains(t, rec.Body.String(), "SECRET", target)
	}

	// Les « .. » d'une adresse brute sont résolus avant toute lecture : au
	// pire, la page du dashboard.
	for _, raw := range []string{"/../secret.txt", "/assets/../../secret.txt", "/%2e%2e/secret.txt"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.Path = strings.ReplaceAll(raw, "%2e", ".")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		assert.NotContains(t, rec.Body.String(), "hors du dossier", raw)
	}
}

// gzipped compresse comme le build du dashboard (web/vite.config.ts).
func gzipped(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := io.WriteString(zw, content)
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func getEncoded(mux http.Handler, method, target string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestDashboard_ServesTheCompressedCopy(t *testing.T) {
	const js, css = "console.log(1)", "body{}"
	dir := dashboardDir(t)
	jsGz, cssGz := gzipped(t, js), gzipped(t, css)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets/index-abc123.js.gz"), jsGz, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets/sub/index-def456.css.gz"), cssGz, 0o600))
	mux := serveDashboard(t, dir)

	for _, c := range []struct {
		target, contentType string
		body                []byte
	}{
		{"/assets/index-abc123.js", "javascript", jsGz},
		{"/assets/sub/index-def456.css", "text/css", cssGz},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := getEncoded(mux, method, c.target, map[string]string{"Accept-Encoding": "gzip, deflate, br"})
			h := rec.Header()
			assert.Equal(t, http.StatusOK, rec.Code, c.target)
			assert.Equal(t, "gzip", h.Get("Content-Encoding"), c.target)
			assert.Equal(t, "Accept-Encoding", h.Get("Vary"), c.target)
			assert.Contains(t, h.Get("Content-Type"), c.contentType, c.target)
			assert.Equal(t, "public, max-age=31536000, immutable", h.Get("Cache-Control"), c.target)
			assert.Contains(t, h.Get("Content-Security-Policy"), "default-src 'self'", c.target)
			if method == http.MethodGet {
				assert.Equal(t, c.body, rec.Body.Bytes(), c.target)
			} else {
				assert.Empty(t, rec.Body.Bytes(), c.target)
			}
		}
	}

	// Une revalidation ne renvoie ni contenu ni encodage.
	first := getEncoded(mux, http.MethodGet, "/assets/index-abc123.js", map[string]string{"Accept-Encoding": "gzip"})
	again := getEncoded(mux, http.MethodGet, "/assets/index-abc123.js", map[string]string{
		"Accept-Encoding": "gzip", "If-Modified-Since": first.Header().Get("Last-Modified"),
	})
	assert.Equal(t, http.StatusNotModified, again.Code)
	assert.Empty(t, again.Header().Get("Content-Encoding"))
	assert.Equal(t, "Accept-Encoding", again.Header().Get("Vary"))
}

func TestDashboard_NegotiatesTheEncoding(t *testing.T) {
	const js = "console.log(1)"
	dir := dashboardDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets/index-abc123.js.gz"), gzipped(t, js), 0o600))
	mux := serveDashboard(t, dir)

	for accept, compressed := range map[string]bool{
		"gzip":                true,
		"GZIP":                true,
		"br, gzip;q=0.5":      true,
		"*":                   true,
		"":                    false,
		"br":                  false,
		"identity":            false,
		"gzip;q=0":            false,
		"gzip; q=0.000":       false,
		"*, gzip;q=0":         false,
		"gzip;q=0, *":         false,
		"*;q=0":               false,
		"gzip;q=illisible":    false,
		"gzipped, not-a-gzip": false,
	} {
		rec := getEncoded(mux, http.MethodGet, "/assets/index-abc123.js", map[string]string{"Accept-Encoding": accept})
		assert.Equal(t, http.StatusOK, rec.Code, accept)
		assert.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"), accept)
		if compressed {
			assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"), accept)
			continue
		}
		assert.Empty(t, rec.Header().Get("Content-Encoding"), accept)
		assert.Equal(t, js, rec.Body.String(), accept)
	}
}

// Une condition non remplie donne une réponse 412 sans corps : elle ne doit pas
// annoncer la taille de la copie, sinon le client attend des octets absents.
func TestDashboard_CompressedCopyFailedPrecondition(t *testing.T) {
	dir := dashboardDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets", "index-abc123.js.gz"), gzipped(t, "console.log(1)"), 0o600))
	srv := httptest.NewServer(serveDashboard(t, dir))
	defer srv.Close()

	for key, value := range map[string]string{
		"If-Match":            `"x"`,
		"If-Unmodified-Since": "Mon, 01 Jan 2001 00:00:00 GMT",
	} {
		req, err := http.NewRequest(http.MethodGet, srv.URL+"/assets/index-abc123.js", nil)
		require.NoError(t, err)
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set(key, value)
		res, err := srv.Client().Do(req)
		require.NoError(t, err)
		body, err := io.ReadAll(res.Body)
		_ = res.Body.Close()
		require.NoError(t, err, key)
		assert.Equal(t, http.StatusPreconditionFailed, res.StatusCode, key)
		assert.Empty(t, body, key)
	}
}

// La copie compressée suit les mêmes règles que les autres fichiers : sans
// elle, ou si elle sort du dossier, le fichier d'origine est servi.
func TestDashboard_CompressedCopyKeepsTheProtections(t *testing.T) {
	dir := dashboardDir(t)
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	require.NoError(t, os.Symlink(secret, filepath.Join(dir, "assets/index-abc123.js.gz")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets/orphan.js.gz"), gzipped(t, "orphelin"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets/font-abc123.woff2.gz"), gzipped(t, "wOF2"), 0o600))
	mux := serveDashboard(t, dir)
	gz := map[string]string{"Accept-Encoding": "gzip"}

	for target, body := range map[string]string{
		"/assets/index-abc123.js":      "console.log(1)",
		"/assets/sub/index-def456.css": "body{}",
		"/assets/font-abc123.woff2":    "wOF2",
		"/":                            indexHTML,
	} {
		rec := getEncoded(mux, http.MethodGet, target, gz)
		assert.Equal(t, http.StatusOK, rec.Code, target)
		assert.Empty(t, rec.Header().Get("Content-Encoding"), target)
		assert.Equal(t, body, rec.Body.String(), target)
	}
	assert.Empty(t, getEncoded(mux, http.MethodGet, "/assets/font-abc123.woff2", gz).Header().Get("Vary"))
	assert.Equal(t, http.StatusNotFound, getEncoded(mux, http.MethodGet, "/assets/orphan.js", gz).Code)
}

func TestDashboard_RefusesWrites(t *testing.T) {
	mux := serveDashboard(t, dashboardDir(t))
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := get(mux, method, "/")
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, method)
		assert.Equal(t, "GET, HEAD", rec.Header().Get("Allow"), method)
	}
}

func TestDashboard_SecurityHeaders(t *testing.T) {
	mux := serveDashboard(t, dashboardDir(t))
	for _, target := range []string{"/", "/assets/index-abc123.js", "/.env"} {
		h := get(mux, http.MethodGet, target).Header()
		csp := h.Get("Content-Security-Policy")
		assert.Contains(t, csp, "default-src 'self'", target)
		assert.Contains(t, csp, "frame-ancestors 'none'", target)
		assert.NotContains(t, csp, "unsafe", target)
		assert.Equal(t, "nosniff", h.Get("X-Content-Type-Options"), target)
		assert.Equal(t, "DENY", h.Get("X-Frame-Options"), target)
		assert.Equal(t, "no-referrer", h.Get("Referrer-Policy"), target)
	}
}

func TestNewDashboardHandler_RequiresABuild(t *testing.T) {
	_, err := transportHTTP.NewDashboardHandler(t.TempDir())
	require.ErrorContains(t, err, "index.html")

	_, err = transportHTTP.NewDashboardHandler(filepath.Join(t.TempDir(), "absent"))
	require.Error(t, err)
}

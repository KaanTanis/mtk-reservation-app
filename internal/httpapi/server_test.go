package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"reservation/internal/config"
	"reservation/internal/db"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(t.Context(), t.TempDir()+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return New(cfg, d)
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer(t).Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestUnknownAPIIsJSON404(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer(t).Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/api/nope", nil))
	if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestSPAFallback(t *testing.T) {
	dist := fstest.MapFS{
		"index.html":    {Data: []byte("<html>spa</html>")},
		"assets/app.js": {Data: []byte("js")},
	}
	h := spaHandler(dist)

	cases := []struct{ path, want, cache string }{
		{"/", "spa", "no-cache"},
		{"/plan/duzenle", "spa", "no-cache"},
		{"/r/abc123", "spa", "no-cache"},
		{"/assets/app.js", "js", "public, max-age=31536000, immutable"},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), c.want) || rec.Header().Get("Cache-Control") != c.cache {
			t.Errorf("%s: got %d %q cache=%q", c.path, rec.Code, rec.Body, rec.Header().Get("Cache-Control"))
		}
	}
}

func TestRedactPathHidesShareTokens(t *testing.T) {
	cases := map[string]string{
		"/r/abcDEF123":            "/r/[gizli]",
		"/api/public/r/abcDEF123": "/api/public/r/[gizli]",
		"/api/reservations/5":     "/api/reservations/5",
		"/r/":                     "/r/",
	}
	for in, want := range cases {
		if got := redactPath(in); got != want {
			t.Errorf("%s → %s, want %s", in, got, want)
		}
	}
}

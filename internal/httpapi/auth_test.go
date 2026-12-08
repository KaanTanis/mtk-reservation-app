package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"reservation/internal/auth"
)

const testEmail, testPassword = "ayse@ornek.com", "dogru-sifre-1"

func withUser(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	s := testServer(t)
	if _, err := s.db.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CreateUser(t.Context(), s.db, "Ayşe", testEmail, testPassword); err != nil {
		t.Fatal(err)
	}
	return s, s.Routes()
}

type req struct {
	method, path, body string
	cookie             *http.Cookie
	header             map[string]string
	remote             string
}

func do(h http.Handler, q req) *httptest.ResponseRecorder {
	r := httptest.NewRequest(q.method, q.path, strings.NewReader(q.body))
	if q.body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if q.cookie != nil {
		r.AddCookie(q.cookie)
	}
	for k, v := range q.header {
		r.Header.Set(k, v)
	}
	if q.remote != "" {
		r.RemoteAddr = q.remote
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func loginBody(email, pw string) string {
	b, _ := json.Marshal(loginRequest{Email: email, Password: pw})
	return string(b)
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookie {
			return c
		}
	}
	t.Fatalf("no session cookie (status %d, body %s)", rec.Code, rec.Body)
	return nil
}

func errorCode(rec *httptest.ResponseRecorder) string {
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(rec.Body.Bytes(), &body)
	return body.Error.Code
}

func TestLoginMeLogout(t *testing.T) {
	s, h := withUser(t)

	if rec := do(h, req{method: "GET", path: "/api/me"}); rec.Code != 401 {
		t.Fatalf("me without cookie: %d", rec.Code)
	}

	rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(" AYSE@ornek.com ", testPassword)})
	if rec.Code != 200 {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	c := sessionCookie(t, rec)
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure || c.MaxAge != int(auth.SessionTTL.Seconds()) {
		t.Fatalf("cookie flags: %+v", c)
	}

	// Only the hash is stored.
	var stored string
	s.db.R.QueryRow(`SELECT token_hash FROM sessions`).Scan(&stored)
	if stored == c.Value || stored != auth.HashToken(c.Value) {
		t.Fatalf("stored %q for token %q", stored, c.Value)
	}

	rec = do(h, req{method: "GET", path: "/api/me", cookie: c})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"email":"ayse@ornek.com"`) {
		t.Fatalf("me: %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"timezone":"Europe/Istanbul"`) {
		t.Fatalf("me config: %s", rec.Body)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatal("me leaks password hash")
	}

	rec = do(h, req{method: "POST", path: "/api/logout", cookie: c})
	if rec.Code != 204 || sessionCookie(t, rec).MaxAge >= 0 {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec := do(h, req{method: "GET", path: "/api/me", cookie: c}); rec.Code != 401 {
		t.Fatalf("me after logout: %d", rec.Code)
	}
}

func TestLoginFailures(t *testing.T) {
	s, h := withUser(t)
	cases := map[string]string{
		"wrong password": loginBody(testEmail, "yanlis-sifre"),
		"unknown email":  loginBody("yok@ornek.com", testPassword),
	}
	for name, body := range cases {
		rec := do(h, req{method: "POST", path: "/api/login", body: body, remote: "10.0.0." + name[:1] + ":1"})
		if rec.Code != 401 || errorCode(rec) != "invalid_credentials" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}

	if err := auth.SetActive(t.Context(), s.db, testEmail, false); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword), remote: "10.0.1.1:1"}); rec.Code != 401 {
		t.Errorf("disabled user login: %d", rec.Code)
	}

	if rec := do(h, req{method: "POST", path: "/api/login", body: "email=x", remote: "10.0.2.1:1",
		header: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}}); rec.Code != 415 {
		t.Errorf("form body: %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	_, h := withUser(t)
	bad := loginBody(testEmail, "yanlis-sifre")
	for i := range 5 {
		if rec := do(h, req{method: "POST", path: "/api/login", body: bad, remote: "203.0.113.5:1"}); rec.Code != 401 {
			t.Fatalf("attempt %d: %d", i+1, rec.Code)
		}
	}
	rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword), remote: "203.0.113.5:1"})
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("6th attempt: %d", rec.Code)
	}
	// Another client is unaffected.
	if rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword), remote: "203.0.113.6:1"}); rec.Code != 200 {
		t.Fatalf("other ip: %d", rec.Code)
	}
}

func TestCrossOriginMutationRejected(t *testing.T) {
	_, h := withUser(t)
	body := loginBody(testEmail, testPassword)

	evil := do(h, req{method: "POST", path: "/api/login", body: body, remote: "198.51.100.1:1",
		header: map[string]string{"Origin": "https://kotu.example", "Sec-Fetch-Site": "cross-site"}})
	if evil.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST: %d", evil.Code)
	}
	evilNoFetchMeta := do(h, req{method: "POST", path: "/api/login", body: body, remote: "198.51.100.2:1",
		header: map[string]string{"Origin": "https://kotu.example"}})
	if evilNoFetchMeta.Code != http.StatusForbidden {
		t.Fatalf("foreign Origin POST: %d", evilNoFetchMeta.Code)
	}
	same := do(h, req{method: "POST", path: "/api/login", body: body, remote: "198.51.100.3:1",
		header: map[string]string{"Origin": "http://example.com", "Sec-Fetch-Site": "same-origin"}})
	if same.Code != 200 {
		t.Fatalf("same-origin POST: %d %s", same.Code, same.Body)
	}
}

func TestExpiredSession(t *testing.T) {
	s, h := withUser(t)
	c := sessionCookie(t, do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword)}))

	s.sessions.Now = func() time.Time { return time.Now().Add(auth.SessionTTL + time.Minute) }
	if rec := do(h, req{method: "GET", path: "/api/me", cookie: c}); rec.Code != 401 {
		t.Fatalf("expired session accepted: %d", rec.Code)
	}
	if n, err := s.sessions.Cleanup(t.Context()); err != nil || n != 1 {
		t.Fatalf("cleanup: n=%d err=%v", n, err)
	}
}

func TestSecureCookieInProduction(t *testing.T) {
	s, _ := withUser(t)
	s.cfg.Production = true
	c := sessionCookie(t, do(s.Routes(), req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword)}))
	if !c.Secure {
		t.Fatal("cookie not Secure in production")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 1.2.3.4")
	if got := clientIP(r, false); got != "127.0.0.1" {
		t.Errorf("untrusted proxy: %s", got)
	}
	if got := clientIP(r, true); got != "1.2.3.4" {
		t.Errorf("trusted proxy: %s", got)
	}
}

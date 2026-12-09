package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"reservation/internal/auth"
)

func loginAs(t *testing.T, h http.Handler, email, pw, remote string) *http.Cookie {
	t.Helper()
	rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(email, pw), remote: remote})
	if rec.Code != 200 {
		t.Fatalf("login %s: %d %s", email, rec.Code, rec.Body)
	}
	return sessionCookie(t, rec)
}

func TestUsersRequireAuth(t *testing.T) {
	_, h := withUser(t)
	for _, q := range []req{
		{method: "GET", path: "/api/users"},
		{method: "POST", path: "/api/users", body: `{}`},
		{method: "POST", path: "/api/users/1/active", body: `{"active":false}`},
		{method: "POST", path: "/api/users/1/password", body: `{}`},
		{method: "POST", path: "/api/me/password", body: `{}`},
	} {
		if rec := do(h, q); rec.Code != 401 {
			t.Errorf("%s %s: %d", q.method, q.path, rec.Code)
		}
	}
}

func TestUserManagement(t *testing.T) {
	s, h := withUser(t)
	c := loginAs(t, h, testEmail, testPassword, "10.1.0.1:1")

	// create
	rec := do(h, req{method: "POST", path: "/api/users", cookie: c, body: `{"name":"Mehmet","email":"Mehmet@Ornek.com","password":"mehmet-sifre-1"}`})
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"email":"mehmet@ornek.com"`) || strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	// duplicate, short password, bad email
	if rec := do(h, req{method: "POST", path: "/api/users", cookie: c, body: `{"name":"X","email":"mehmet@ornek.com","password":"mehmet-sifre-1"}`}); rec.Code != 409 || errorCode(rec) != "email_taken" {
		t.Errorf("duplicate: %d %s", rec.Code, rec.Body)
	}
	for field, body := range map[string]string{
		"password": `{"name":"X","email":"x@ornek.com","password":"kisa"}`,
		"email":    `{"name":"X","email":"yanlis","password":"uzun-sifre-1"}`,
		"name":     `{"name":" ","email":"x@ornek.com","password":"uzun-sifre-1"}`,
	} {
		rec := do(h, req{method: "POST", path: "/api/users", cookie: c, body: body})
		if rec.Code != 422 || errorCode(rec) != "validation" || !strings.Contains(rec.Body.String(), `"`+field+`"`) {
			t.Errorf("%s: %d %s", field, rec.Code, rec.Body)
		}
	}

	// list
	rec = do(h, req{method: "GET", path: "/api/users", cookie: c})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "mehmet@ornek.com") || !strings.Contains(rec.Body.String(), `"active":true`) || strings.Contains(rec.Body.String(), "hash") {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	var mehmetID int64
	s.db.R.QueryRow(`SELECT id FROM users WHERE email='mehmet@ornek.com'`).Scan(&mehmetID)
	var meID int64
	s.db.R.QueryRow(`SELECT id FROM users WHERE email=?`, testEmail).Scan(&meID)

	// reset someone else's password ends their sessions; own goes through /me/password
	mc := loginAs(t, h, "mehmet@ornek.com", "mehmet-sifre-1", "10.1.0.2:1")
	path := func(id int64, suffix string) string { return "/api/users/" + strconv.FormatInt(id, 10) + suffix }
	if rec := do(h, req{method: "POST", path: path(mehmetID, "/password"), cookie: c, body: `{"password":"yeni-sifre-99"}`}); rec.Code != 204 {
		t.Fatalf("reset: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "GET", path: "/api/me", cookie: mc}); rec.Code != 401 {
		t.Errorf("session survived reset: %d", rec.Code)
	}
	loginAs(t, h, "mehmet@ornek.com", "yeni-sifre-99", "10.1.0.3:1")
	if rec := do(h, req{method: "POST", path: path(meID, "/password"), cookie: c, body: `{"password":"yeni-sifre-99"}`}); rec.Code != 409 || errorCode(rec) != "use_own_password" {
		t.Errorf("reset self: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "POST", path: path(9999, "/password"), cookie: c, body: `{"password":"yeni-sifre-99"}`}); rec.Code != 404 {
		t.Errorf("reset unknown: %d", rec.Code)
	}

	// disable: not yourself, others fine, then they can't log in
	if rec := do(h, req{method: "POST", path: path(meID, "/active"), cookie: c, body: `{"active":false}`}); rec.Code != 409 || errorCode(rec) != "self_disable" {
		t.Errorf("disable self: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "POST", path: path(mehmetID, "/active"), cookie: c, body: `{"active":false}`}); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":false`) {
		t.Fatalf("disable: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "POST", path: "/api/login", body: loginBody("mehmet@ornek.com", "yeni-sifre-99"), remote: "10.1.0.4:1"}); rec.Code != 401 {
		t.Errorf("disabled login: %d", rec.Code)
	}
	if rec := do(h, req{method: "POST", path: path(mehmetID, "/active"), cookie: c, body: `{"active":true}`}); rec.Code != 200 {
		t.Errorf("enable: %d", rec.Code)
	}
}

func TestChangeOwnPassword(t *testing.T) {
	s, h := withUser(t)
	c1 := loginAs(t, h, testEmail, testPassword, "10.2.0.1:1")
	c2 := loginAs(t, h, testEmail, testPassword, "10.2.0.2:1") // another device

	change := func(cur, next string) int {
		b := `{"current_password":"` + cur + `","new_password":"` + next + `"}`
		return do(h, req{method: "POST", path: "/api/me/password", cookie: c1, body: b, remote: "10.2.0.9:1"}).Code
	}
	if code := change("yanlis-sifre", "yeni-sifre-123"); code != 422 {
		t.Errorf("wrong current: %d", code)
	}
	if code := change(testPassword, "kisa"); code != 422 {
		t.Errorf("short new: %d", code)
	}
	if code := change(testPassword, testPassword); code != 422 {
		t.Errorf("same password: %d", code)
	}
	if code := change(testPassword, "yeni-sifre-123"); code != 204 {
		t.Fatalf("change: %d", code)
	}
	if rec := do(h, req{method: "GET", path: "/api/me", cookie: c1}); rec.Code != 200 {
		t.Errorf("current session should stay: %d", rec.Code)
	}
	if rec := do(h, req{method: "GET", path: "/api/me", cookie: c2}); rec.Code != 401 {
		t.Errorf("other session should end: %d", rec.Code)
	}
	if rec := do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword), remote: "10.2.0.3:1"}); rec.Code != 401 {
		t.Errorf("old password still works: %d", rec.Code)
	}
	loginAs(t, h, testEmail, "yeni-sifre-123", "10.2.0.4:1")

	// the last active user can't be disabled (by the auth layer, whoever asks)
	var id int64
	s.db.R.QueryRow(`SELECT id FROM users WHERE email=?`, testEmail).Scan(&id)
	if err := auth.SetActiveByID(t.Context(), s.db, id, false); err != auth.ErrLastActiveUser {
		t.Errorf("last user: %v", err)
	}
}

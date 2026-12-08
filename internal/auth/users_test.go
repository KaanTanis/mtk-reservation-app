package auth_test

import (
	"errors"
	"testing"

	"reservation/internal/auth"
	"reservation/internal/db"
	"reservation/internal/db/store"
)

func openDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(t.Context(), t.TempDir()+"/app.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestUserLifecycle(t *testing.T) {
	ctx := t.Context()
	d := openDB(t)

	u, err := auth.CreateUser(ctx, d, "Ayşe Yılmaz", "  Ayse@Example.com ", "gizli-sifre")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "ayse@example.com" || !auth.CheckPassword(u.PasswordHash, "gizli-sifre") {
		t.Fatalf("bad user %+v", u)
	}
	if _, err := auth.CreateUser(ctx, d, "X", "AYSE@example.com", "baska-sifre"); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("duplicate email: %v", err)
	}

	// passwd ends existing sessions
	q := store.New(d.W)
	if err := q.CreateSession(ctx, store.CreateSessionParams{TokenHash: "h1", UserID: u.ID, ExpiresAt: 1 << 40}); err != nil {
		t.Fatal(err)
	}
	if err := auth.SetPassword(ctx, d, "ayse@example.com", "yeni-sifre-123"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.New(d.R).GetSessionUser(ctx, store.GetSessionUserParams{TokenHash: "h1", ExpiresAt: 0}); err == nil {
		t.Fatal("session survived password change")
	}
	u, _ = store.New(d.R).GetUserByID(ctx, u.ID)
	if !auth.CheckPassword(u.PasswordHash, "yeni-sifre-123") {
		t.Fatal("password not updated")
	}

	// disabled users have no live sessions even if one is created
	if err := auth.SetActive(ctx, d, "ayse@example.com", false); err != nil {
		t.Fatal(err)
	}
	q.CreateSession(ctx, store.CreateSessionParams{TokenHash: "h2", UserID: u.ID, ExpiresAt: 1 << 40})
	if _, err := store.New(d.R).GetSessionUser(ctx, store.GetSessionUserParams{TokenHash: "h2", ExpiresAt: 0}); err == nil {
		t.Fatal("disabled user resolved from session")
	}

	if err := auth.SetActive(ctx, d, "yok@example.com", true); !errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}
}

func TestPasswordRules(t *testing.T) {
	if _, err := auth.HashPassword("kisa"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := auth.NormalizeEmail("not-an-email"); err == nil {
		t.Fatal("bad email accepted")
	}
}

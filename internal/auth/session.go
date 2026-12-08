package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"reservation/internal/db"
	"reservation/internal/db/store"
)

const (
	SessionCookie = "rez_session"
	SessionTTL    = 30 * 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("e-posta veya şifre hatalı")
	ErrNoSession          = errors.New("oturum yok ya da süresi dolmuş")
)

// NewToken returns a 256-bit random token for the client and its SHA-256 hex for the DB.
func NewToken() (plain, hash string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	plain = base64.RawURLEncoding.EncodeToString(b)
	return plain, HashToken(plain)
}

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// dummyHash makes a login for an unknown e-mail cost the same bcrypt time as a real one,
// so response timing doesn't reveal which e-mails exist.
var dummyHash, _ = HashPassword("dummy-password-for-timing")

type Sessions struct {
	DB  *db.DB
	Now func() time.Time // overridable in tests
}

func NewSessions(d *db.DB) *Sessions {
	return &Sessions{DB: d, Now: time.Now}
}

// Login checks credentials and creates a session. Returns the plain token for the cookie.
func (s *Sessions) Login(ctx context.Context, email, password string) (string, store.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := store.New(s.DB.R).GetUserByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		CheckPassword(dummyHash, password)
		return "", store.User{}, ErrInvalidCredentials
	} else if err != nil {
		return "", store.User{}, err
	}
	if !CheckPassword(u.PasswordHash, password) || u.IsActive != 1 {
		return "", store.User{}, ErrInvalidCredentials
	}

	plain, hash := NewToken()
	now := s.Now()
	err = s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		return store.New(tx).CreateSession(ctx, store.CreateSessionParams{
			TokenHash: hash,
			UserID:    u.ID,
			ExpiresAt: now.Add(SessionTTL).Unix(),
			CreatedAt: now.Unix(),
		})
	})
	if err != nil {
		return "", store.User{}, err
	}
	return plain, u, nil
}

// User resolves a cookie token to its (active) user.
func (s *Sessions) User(ctx context.Context, plain string) (store.User, error) {
	if plain == "" {
		return store.User{}, ErrNoSession
	}
	u, err := store.New(s.DB.R).GetSessionUser(ctx, store.GetSessionUserParams{
		TokenHash: HashToken(plain),
		ExpiresAt: s.Now().Unix(),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return store.User{}, ErrNoSession
	}
	return u, err
}

func (s *Sessions) Logout(ctx context.Context, plain string) error {
	if plain == "" {
		return nil
	}
	return s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		return store.New(tx).DeleteSession(ctx, HashToken(plain))
	})
}

// Cleanup deletes expired sessions and returns how many were removed.
func (s *Sessions) Cleanup(ctx context.Context) (int64, error) {
	var n int64
	err := s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		var err error
		n, err = store.New(tx).DeleteExpiredSessions(ctx, s.Now().Unix())
		return err
	})
	return n, err
}

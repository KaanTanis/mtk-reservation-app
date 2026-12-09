// Package auth: users, passwords and (from F2) sessions. Everyone is an admin.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"reservation/internal/db"
	"reservation/internal/db/store"
)

const MinPasswordLen = 8

var (
	ErrUserNotFound   = errors.New("kullanıcı bulunamadı")
	ErrEmailTaken     = errors.New("bu e-posta ile kullanıcı zaten var")
	ErrWrongPassword  = errors.New("mevcut şifre hatalı")
	ErrLastActiveUser = errors.New("son aktif kullanıcı kapatılamaz")
)

// FieldError is a validation problem tied to one input field, so the UI can mark it.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Message }

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", &FieldError{"email", fmt.Sprintf("geçersiz e-posta: %q", email)}
	}
	return email, nil
}

func HashPassword(pw string) (string, error) {
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return "", &FieldError{"password", fmt.Sprintf("şifre en az %d karakter olmalı", MinPasswordLen)}
	}
	if len(pw) > 72 { // bcrypt limit
		return "", &FieldError{"password", "şifre en fazla 72 bayt olabilir"}
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func CreateUser(ctx context.Context, d *db.DB, name, email, password string) (store.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return store.User{}, &FieldError{"name", "isim boş olamaz"}
	}
	email, err := NormalizeEmail(email)
	if err != nil {
		return store.User{}, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return store.User{}, err
	}

	var u store.User
	err = d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		if _, err := q.GetUserByEmail(ctx, email); err == nil {
			return ErrEmailTaken
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		now := time.Now().Unix()
		u, err = q.CreateUser(ctx, store.CreateUserParams{
			Name: name, Email: email, PasswordHash: hash, CreatedAt: now, UpdatedAt: now,
		})
		return err
	})
	return u, err
}

// SetPassword changes a user's password and logs them out everywhere.
func SetPassword(ctx context.Context, d *db.DB, email, password string) error {
	email, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		u, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		if _, err := q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{
			PasswordHash: hash, UpdatedAt: time.Now().Unix(), Email: email,
		}); err != nil {
			return err
		}
		return q.DeleteUserSessions(ctx, u.ID)
	})
}

// SetActive enables or disables a user; disabling also ends their sessions.
func SetActive(ctx context.Context, d *db.DB, email string, active bool) error {
	email, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	return d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		u, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		var flag int64
		if active {
			flag = 1
		}
		if _, err := q.SetUserActive(ctx, store.SetUserActiveParams{
			IsActive: flag, UpdatedAt: time.Now().Unix(), Email: email,
		}); err != nil {
			return err
		}
		if !active {
			return q.DeleteUserSessions(ctx, u.ID)
		}
		return nil
	})
}

// SetPasswordByID is the admin reset: it sets a new password for any user and
// logs that user out everywhere.
func SetPasswordByID(ctx context.Context, d *db.DB, id int64, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		n, err := q.UpdateUserPasswordByID(ctx, store.UpdateUserPasswordByIDParams{
			PasswordHash: hash, UpdatedAt: time.Now().Unix(), ID: id,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrUserNotFound
		}
		return q.DeleteUserSessions(ctx, id)
	})
}

// ChangeOwnPassword checks the current password, sets the new one and ends the
// user's other sessions; the session behind keepToken (plain cookie value) stays.
func ChangeOwnPassword(ctx context.Context, d *db.DB, id int64, current, password, keepToken string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		u, err := q.GetUserByID(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		if !CheckPassword(u.PasswordHash, current) {
			return ErrWrongPassword
		}
		if _, err := q.UpdateUserPasswordByID(ctx, store.UpdateUserPasswordByIDParams{
			PasswordHash: hash, UpdatedAt: time.Now().Unix(), ID: id,
		}); err != nil {
			return err
		}
		return q.DeleteUserSessionsExcept(ctx, store.DeleteUserSessionsExceptParams{
			UserID: id, TokenHash: HashToken(keepToken),
		})
	})
}

// SetActiveByID enables or disables a user. Disabling ends their sessions and is
// refused for the last active user, so nobody can lock everyone out.
func SetActiveByID(ctx context.Context, d *db.DB, id int64, active bool) error {
	return d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		u, err := q.GetUserByID(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		if !active && u.IsActive == 1 {
			n, err := q.CountActiveUsers(ctx)
			if err != nil {
				return err
			}
			if n <= 1 {
				return ErrLastActiveUser
			}
		}
		var flag int64
		if active {
			flag = 1
		}
		if _, err := q.SetUserActiveByID(ctx, store.SetUserActiveByIDParams{
			IsActive: flag, UpdatedAt: time.Now().Unix(), ID: id,
		}); err != nil {
			return err
		}
		if !active {
			return q.DeleteUserSessions(ctx, id)
		}
		return nil
	})
}

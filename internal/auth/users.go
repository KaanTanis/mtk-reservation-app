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
	ErrUserNotFound = errors.New("kullanıcı bulunamadı")
	ErrEmailTaken   = errors.New("bu e-posta ile kullanıcı zaten var")
)

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", fmt.Errorf("geçersiz e-posta: %q", email)
	}
	return email, nil
}

func HashPassword(pw string) (string, error) {
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return "", fmt.Errorf("şifre en az %d karakter olmalı", MinPasswordLen)
	}
	if len(pw) > 72 { // bcrypt limit
		return "", errors.New("şifre en fazla 72 bayt olabilir")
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
		return store.User{}, errors.New("isim boş olamaz")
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

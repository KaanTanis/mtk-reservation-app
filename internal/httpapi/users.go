package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"reservation/internal/auth"
	"reservation/internal/db/store"
)

// User management. Everyone is an admin, so any signed-in user may use these.

type accountJSON struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func toAccountJSON(u store.User) accountJSON {
	return accountJSON{ID: u.ID, Name: u.Name, Email: u.Email, Active: u.IsActive == 1, CreatedAt: time.Unix(u.CreatedAt, 0)}
}

// writeAuthError maps auth package errors to responses; anything unknown is a 500.
func writeAuthError(w http.ResponseWriter, what string, err error) {
	var fe *auth.FieldError
	switch {
	case errors.As(err, &fe):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "validation", "Lütfen işaretli alanları düzeltin.",
			map[string]any{"fields": map[string]string{fe.Field: fe.Message}})
	case errors.Is(err, auth.ErrEmailTaken):
		writeErrorDetails(w, http.StatusConflict, "email_taken", "Bu e-posta ile kullanıcı zaten var.",
			map[string]any{"fields": map[string]string{"email": "Bu e-posta zaten kayıtlı."}})
	case errors.Is(err, auth.ErrWrongPassword):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "wrong_password", "Mevcut şifre hatalı.",
			map[string]any{"fields": map[string]string{"current_password": "Mevcut şifre hatalı."}})
	case errors.Is(err, auth.ErrLastActiveUser):
		writeError(w, http.StatusConflict, "last_active_user", "Son aktif kullanıcı kapatılamaz.")
	case errors.Is(err, auth.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Kullanıcı bulunamadı.")
	default:
		slog.Error(what, "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
	}
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := store.New(s.db.R).ListUsers(r.Context())
	if err != nil {
		writeAuthError(w, "list users", err)
		return
	}
	out := make([]accountJSON, 0, len(users))
	for _, u := range users {
		out = append(out, toAccountJSON(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if !readJSON(w, r, &req) {
		return
	}
	u, err := auth.CreateUser(r.Context(), s.db, req.Name, req.Email, req.Password)
	if err != nil {
		writeAuthError(w, "create user", err)
		return
	}
	slog.Info("kullanıcı eklendi", "id", u.ID, "by", currentUser(r).ID)
	writeJSON(w, http.StatusCreated, toAccountJSON(u))
}

type setActiveRequest struct {
	Active bool `json:"active"`
}

func (s *Server) handleSetUserActive(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req setActiveRequest
	if !readJSON(w, r, &req) {
		return
	}
	if !req.Active && id == currentUser(r).ID {
		writeError(w, http.StatusConflict, "self_disable", "Kendi hesabınızı kapatamazsınız.")
		return
	}
	if err := auth.SetActiveByID(r.Context(), s.db, id, req.Active); err != nil {
		writeAuthError(w, "set user active", err)
		return
	}
	slog.Info("kullanıcı durumu değişti", "id", id, "active", req.Active, "by", currentUser(r).ID)
	u, err := store.New(s.db.R).GetUserByID(r.Context(), id)
	if err != nil {
		writeAuthError(w, "get user", err)
		return
	}
	writeJSON(w, http.StatusOK, toAccountJSON(u))
}

type resetPasswordRequest struct {
	Password string `json:"password"`
}

// handleResetUserPassword lets any user set a new password for another account.
// Changing your own password goes through /api/me/password, which asks for the old one.
func (s *Server) handleResetUserPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if id == currentUser(r).ID {
		writeError(w, http.StatusConflict, "use_own_password", "Kendi şifrenizi “Şifremi değiştir” sayfasından değiştirin.")
		return
	}
	var req resetPasswordRequest
	if !readJSON(w, r, &req) {
		return
	}
	if err := auth.SetPasswordByID(r.Context(), s.db, id, req.Password); err != nil {
		writeAuthError(w, "reset password", err)
		return
	}
	slog.Info("şifre sıfırlandı", "id", id, "by", currentUser(r).ID)
	w.WriteHeader(http.StatusNoContent)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) handleChangeOwnPassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.NewPassword == req.CurrentPassword {
		writeErrorDetails(w, http.StatusUnprocessableEntity, "validation", "Lütfen işaretli alanları düzeltin.",
			map[string]any{"fields": map[string]string{"new_password": "Yeni şifre eskisinden farklı olmalı."}})
		return
	}
	err := auth.ChangeOwnPassword(r.Context(), s.db, currentUser(r).ID, req.CurrentPassword, req.NewPassword, sessionToken(r))
	var fe *auth.FieldError
	if errors.As(err, &fe) && fe.Field == "password" {
		fe.Field = "new_password"
	}
	if err != nil {
		writeAuthError(w, "change password", err)
		return
	}
	slog.Info("şifre değiştirildi", "id", currentUser(r).ID)
	w.WriteHeader(http.StatusNoContent)
}

package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"reservation/internal/auth"
	"reservation/internal/db/store"
)

type ctxKey int

const userKey ctxKey = 1

type userJSON struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func toUserJSON(u store.User) userJSON {
	return userJSON{ID: u.ID, Name: u.Name, Email: u.Email}
}

// currentUser is only valid inside handlers wrapped by requireAuth.
func currentUser(r *http.Request) store.User {
	return r.Context().Value(userKey).(store.User)
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(auth.SessionCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, maxAge time.Duration) {
	c := &http.Cookie{
		Name:     auth.SessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.Production,
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge > 0 {
		c.MaxAge = int(maxAge.Seconds())
		c.Expires = time.Now().Add(maxAge)
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (s *Server) requireAuth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.sessions.User(r.Context(), sessionToken(r))
		if err != nil {
			if !errors.Is(err, auth.ErrNoSession) {
				slog.Error("session lookup", "err", err)
				writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
				return
			}
			writeError(w, http.StatusUnauthorized, "unauthorized", "Oturum açmanız gerekiyor.")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !readJSON(w, r, &req) {
		return
	}
	token, u, err := s.sessions.Login(r.Context(), req.Email, req.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "E-posta veya şifre hatalı.")
		return
	} else if err != nil {
		slog.Error("login", "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
		return
	}
	s.setSessionCookie(w, token, auth.SessionTTL)
	writeJSON(w, http.StatusOK, s.meResponse(u))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if err := s.sessions.Logout(r.Context(), sessionToken(r)); err != nil {
		slog.Error("logout", "err", err)
	}
	s.setSessionCookie(w, "", 0)
	w.WriteHeader(http.StatusNoContent)
}

type meResponse struct {
	User     userJSON `json:"user"`
	Venue    string   `json:"venue"`
	Timezone string   `json:"timezone"` // to tell upcoming events from past ones
}

func (s *Server) meResponse(u store.User) meResponse {
	return meResponse{User: toUserJSON(u), Venue: s.cfg.VenueName, Timezone: s.cfg.Location.String()}
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.meResponse(currentUser(r)))
}

// cleanupSessions removes expired sessions now and then once a day until ctx ends.
func (s *Server) cleanupSessions(ctx context.Context) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		if n, err := s.sessions.Cleanup(ctx); err != nil {
			slog.Error("session cleanup", "err", err)
		} else if n > 0 {
			slog.Info("süresi dolan oturumlar silindi", "n", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

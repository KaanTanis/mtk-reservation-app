// Package httpapi wires HTTP routes: the JSON API under /api, /healthz and the embedded SPA.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"reservation/internal/auth"
	"reservation/internal/booking"
	"reservation/internal/config"
	"reservation/internal/db"
	"reservation/web"
)

// Version is overridden at build time: -ldflags "-X reservation/internal/httpapi.Version=..."
var Version = "dev"

type Server struct {
	cfg           *config.Config
	db            *db.DB
	sessions      *auth.Sessions
	booking       *booking.Service
	loginLimiter  *ipLimiter
	publicLimiter *ipLimiter
}

func New(cfg *config.Config, d *db.DB) *Server {
	return &Server{
		cfg:      cfg,
		db:       d,
		sessions: auth.NewSessions(d),
		booking:  &booking.Service{DB: d},
		// 5 attempts at once, then one more every 12 s (= 5 per minute).
		loginLimiter: newIPLimiter(12*time.Second, 5, cfg.TrustProxy),
		// Public share pages: 30 at once, then one every 2 s per client.
		publicLimiter: newIPLimiter(2*time.Second, 30, cfg.TrustProxy),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)

	// Public
	mux.Handle("POST /api/login", s.loginLimiter.middleware(http.HandlerFunc(s.handleLogin)))
	mux.HandleFunc("POST /api/logout", s.handleLogout)

	// Signed-in (everyone is an admin)
	mux.Handle("GET /api/me", s.requireAuth(s.handleMe))
	mux.Handle("POST /api/me/password", s.loginLimiter.middleware(s.requireAuth(s.handleChangeOwnPassword)))
	mux.Handle("GET /api/users", s.requireAuth(s.handleListUsers))
	mux.Handle("POST /api/users", s.requireAuth(s.handleCreateUser))
	mux.Handle("POST /api/users/{id}/active", s.requireAuth(s.handleSetUserActive))
	mux.Handle("POST /api/users/{id}/password", s.requireAuth(s.handleResetUserPassword))
	mux.Handle("GET /api/tables", s.requireAuth(s.handleListTables))
	mux.Handle("PUT /api/tables/layout", s.requireAuth(s.handleSaveLayout))
	mux.Handle("GET /api/events", s.requireAuth(s.handleListEvents))
	mux.Handle("POST /api/events", s.requireAuth(s.handleCreateEvent))
	mux.Handle("GET /api/events/{id}", s.requireAuth(s.handleGetEvent))
	mux.Handle("PUT /api/events/{id}", s.requireAuth(s.handleUpdateEvent))
	mux.Handle("DELETE /api/events/{id}", s.requireAuth(s.handleDeleteEvent))
	mux.Handle("POST /api/events/{id}/reservations", s.requireAuth(s.handleCreateReservation))
	mux.Handle("GET /api/reservations/{id}", s.requireAuth(s.handleGetReservation))
	mux.Handle("PUT /api/reservations/{id}", s.requireAuth(s.handleUpdateReservation))
	mux.Handle("POST /api/reservations/{id}/status", s.requireAuth(s.handleChangeStatus))
	mux.Handle("GET /api/reservations/{id}/share", s.requireAuth(s.handleShareStatus))
	mux.Handle("POST /api/reservations/{id}/share", s.requireAuth(s.handleCreateShare))
	mux.Handle("DELETE /api/reservations/{id}/share", s.requireAuth(s.handleRevokeShare))

	// Public share endpoints (no login; rate limited, never leak internal data)
	mux.Handle("GET /api/public/r/{token}", s.publicLimiter.middleware(publicHeaders(http.HandlerFunc(s.handlePublicReservation))))
	mux.Handle("GET /api/public/events/{token}", s.publicLimiter.middleware(publicHeaders(http.HandlerFunc(s.handlePublicEvent))))
	mux.Handle("GET /api/public/floor-plan", s.publicLimiter.middleware(publicHeaders(http.HandlerFunc(s.handlePublicFloorPlan))))

	// Unknown API paths must return JSON 404, never the SPA's index.html.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Bulunamadı")
	})
	mux.Handle("/", spaHandler(web.Dist()))

	// CrossOriginProtection rejects state-changing requests sent by other sites
	// (Sec-Fetch-Site / Origin checks) — our CSRF defence.
	return securityHeaders(logRequests(http.NewCrossOriginProtection().Handler(mux)))
}

// handleHealth also proves the database is readable.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	var one int
	if err := s.db.R.QueryRowContext(r.Context(), "SELECT 1").Scan(&one); err != nil {
		slog.Error("healthz db", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_error", "version": Version})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": Version})
}

// Serve runs the HTTP server until ctx is cancelled, then shuts down gracefully.
func Serve(ctx context.Context, cfg *config.Config, d *db.DB) error {
	srv := &http.Server{
		Addr:              cfg.Addr,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	app := New(cfg, d)
	srv.Handler = app.Routes()
	go app.cleanupSessions(ctx)

	errc := make(chan error, 1)
	go func() {
		slog.Info("sunucu başladı", "addr", cfg.Addr, "version", Version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	slog.Info("sunucu kapanıyor")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

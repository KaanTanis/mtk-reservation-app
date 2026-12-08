package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"reservation/internal/auth"
	"reservation/internal/booking"
	"reservation/internal/db/store"
)

const (
	shareTokenLen = 43 // base64url (no padding) of 32 random bytes
	// A link stops working this many days after the event.
	shareExpiryDays = 30
	// last_accessed_at is refreshed at most this often (avoids a write per page view).
	shareTouchEvery = 60 * time.Second

	publicNotFoundMsg = "Bu link geçersiz ya da süresi dolmuş."
)

func (s *Server) now() time.Time {
	if s.booking.Now != nil {
		return s.booking.Now()
	}
	return time.Now()
}

// expired reports whether a link for an event on date (YYYY-MM-DD) has run out.
func (s *Server) expired(date string) bool {
	d, err := time.ParseInLocation(booking.DateLayout, date, s.cfg.Location)
	if err != nil {
		return true
	}
	return !s.now().Before(d.AddDate(0, 0, shareExpiryDays+1))
}

// Staff: GET|POST|DELETE /api/reservations/{id}/share. Only the SHA-256 of the token is
// stored, so the link can be shown once, at creation; afterwards only its state is known.

func (s *Server) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	plain, hash := auth.NewToken()
	now := s.now()
	err := s.db.WriteTx(r.Context(), func(tx *sql.Tx) error {
		q := store.New(tx)
		if _, err := q.GetReservation(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
			return booking.ErrNotFound
		} else if err != nil {
			return err
		}
		if err := q.RevokeActiveShareTokens(r.Context(), store.RevokeActiveShareTokensParams{
			RevokedAt: sql.NullInt64{Int64: now.Unix(), Valid: true}, ReservationID: id,
		}); err != nil {
			return err
		}
		return q.InsertShareToken(r.Context(), store.InsertShareTokenParams{
			ReservationID: id, TokenHash: hash, CreatedAt: now.Unix(),
		})
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"url":        strings.TrimRight(s.cfg.BaseURL, "/") + "/r/" + plain,
		"created_at": now.In(s.cfg.Location).Format(time.RFC3339),
	})
}

func (s *Server) handleRevokeShare(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.db.WriteTx(r.Context(), func(tx *sql.Tx) error {
		q := store.New(tx)
		if _, err := q.GetReservation(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
			return booking.ErrNotFound
		} else if err != nil {
			return err
		}
		return q.RevokeActiveShareTokens(r.Context(), store.RevokeActiveShareTokensParams{
			RevokedAt: sql.NullInt64{Int64: s.now().Unix(), Valid: true}, ReservationID: id,
		})
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleShareStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	q := store.New(s.db.R)
	if _, err := q.GetReservation(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
		writeServiceError(w, r, booking.ErrNotFound)
		return
	} else if err != nil {
		writeServiceError(w, r, err)
		return
	}
	out := map[string]any{"active": false, "created_at": nil, "last_accessed_at": nil}
	tok, err := q.GetActiveShareByReservation(r.Context(), id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		writeServiceError(w, r, err)
		return
	default:
		loc := s.cfg.Location
		out["active"] = true
		out["created_at"] = time.Unix(tok.CreatedAt, 0).In(loc).Format(time.RFC3339)
		if tok.LastAccessedAt.Valid {
			out["last_accessed_at"] = time.Unix(tok.LastAccessedAt.Int64, 0).In(loc).Format(time.RFC3339)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// publicHeaders keeps public pages out of search engines and referrers.
func publicHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Robots-Tag", "noindex, nofollow, noarchive")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func publicNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", publicNotFoundMsg)
}

func validShareToken(t string) bool {
	if len(t) != shareTokenLen {
		return false
	}
	for i := 0; i < len(t); i++ {
		c := t[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// Public: GET /api/public/r/{token}. Exactly the fields a customer needs: no IDs, phone,
// internal note, staff names or history. Unknown, malformed, revoked and expired links
// all get the same 404.
func (s *Server) handlePublicReservation(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if !validShareToken(token) {
		publicNotFound(w)
		return
	}
	ctx := r.Context()
	now := s.now()
	q := store.New(s.db.R)
	row, err := q.GetPublicShareByHash(ctx, auth.HashToken(token))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && s.expired(row.EventDate)) {
		publicNotFound(w)
		return
	} else if err != nil {
		writeServiceError(w, r, err)
		return
	}
	tables, err := q.ListTablesForReservations(ctx, []int64{row.ReservationID})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	if !row.LastAccessedAt.Valid || now.Unix()-row.LastAccessedAt.Int64 >= int64(shareTouchEvery/time.Second) {
		if err := s.db.WriteTx(ctx, func(tx *sql.Tx) error {
			return store.New(tx).TouchShareToken(ctx, store.TouchShareTokenParams{
				Now:       sql.NullInt64{Int64: now.Unix(), Valid: true},
				ID:        row.TokenID,
				OlderThan: sql.NullInt64{Int64: now.Add(-shareTouchEvery).Unix() + 1, Valid: true},
			})
		}); err != nil {
			slog.Error("share last_accessed_at", "err", err)
		}
	}

	type tableJSON struct {
		Code     string `json:"code"`
		Capacity int64  `json:"capacity"`
	}
	tj := make([]tableJSON, len(tables))
	for i, t := range tables {
		tj[i] = tableJSON{t.Code, t.Capacity}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"venue":       s.cfg.VenueName,
		"event":       row.EventName,
		"date":        row.EventDate,
		"guest_name":  minimizeName(row.GuestName),
		"party_size":  row.PartySize,
		"status":      row.Status,
		"public_note": row.PublicNote,
		"tables":      tj,
	})
}

// minimizeName shortens a full name for the public page: "Ahmet Yılmaz" -> "Ahmet Y.".
// The last word is reduced to its first letter (upper-cased with Turkish rules).
func minimizeName(full string) string {
	words := strings.Fields(full)
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	last := []rune(words[len(words)-1])
	initial := strings.ToUpperSpecial(unicode.TurkishCase, string(last[0]))
	return strings.Join(words[:len(words)-1], " ") + " " + initial + "."
}

// Public: GET /api/public/floor-plan. Layout of the active tables only; no IDs and no
// reservation or occupancy information. Same for everyone, so it may be cached.
func (s *Server) handlePublicFloorPlan(w http.ResponseWriter, r *http.Request) {
	tables, err := store.New(s.db.R).ListActiveTables(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	type layoutJSON struct {
		Code     string  `json:"code"`
		Capacity int64   `json:"capacity"`
		Shape    string  `json:"shape"`
		Cx       float64 `json:"cx"`
		Cy       float64 `json:"cy"`
		Width    float64 `json:"width"`
		Height   float64 `json:"height"`
		Rotation float64 `json:"rotation"`
	}
	out := make([]layoutJSON, len(tables))
	for i, t := range tables {
		out[i] = layoutJSON{t.Code, t.Capacity, t.Shape, t.Cx, t.Cy, t.Width, t.Height, t.Rotation}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if err := json.NewEncoder(w).Encode(map[string]any{"venue": s.cfg.VenueName, "tables": out}); err != nil {
		slog.Error("json encode", "err", err)
	}
}

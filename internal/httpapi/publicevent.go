package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"reservation/internal/db/store"
)

// Public: GET /api/public/events/{token}. The salon plan of one organisation with each table
// marked free or taken, for the link staff send to a customer who is choosing a table.
// Whoever has the (unguessable) code sees only this: the event's name and date and, per
// table, taken or not. No names, phones, notes, statuses or IDs. Never cached, because
// availability changes by the minute. A table that is not for sale counts as taken.
func (s *Server) handlePublicEvent(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if len(token) < 16 || len(token) > 64 {
		publicNotFound(w)
		return
	}
	q := store.New(s.db.R)
	e, err := q.GetEventByPublicToken(r.Context(), token)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && s.expired(e.EventDate)) {
		publicNotFound(w)
		return
	} else if err != nil {
		slog.Error("public event", "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
		return
	}
	tables, err := q.ListActiveTables(r.Context())
	if err != nil {
		slog.Error("public event tables", "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
		return
	}
	occ, err := q.EventOccupancy(r.Context(), e.ID)
	if err != nil {
		slog.Error("public event occupancy", "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
		return
	}
	held := make(map[int64]bool, len(occ))
	for _, o := range occ {
		held[o.TableID] = true
	}

	type tableJSON struct {
		Code     string  `json:"code"`
		Capacity int64   `json:"capacity"`
		Shape    string  `json:"shape"`
		Cx       float64 `json:"cx"`
		Cy       float64 `json:"cy"`
		Width    float64 `json:"width"`
		Height   float64 `json:"height"`
		Rotation float64 `json:"rotation"`
		Taken    bool    `json:"taken"`
	}
	out := make([]tableJSON, len(tables))
	for i, t := range tables {
		out[i] = tableJSON{t.Code, t.Capacity, t.Shape, t.Cx, t.Cy, t.Width, t.Height, t.Rotation, held[t.ID] || t.IsReservable == 0}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	err = json.NewEncoder(w).Encode(map[string]any{
		"venue":  s.cfg.VenueName,
		"event":  map[string]string{"name": e.Name, "date": e.EventDate},
		"tables": out,
	})
	if err != nil {
		slog.Error("json encode", "err", err)
	}
}

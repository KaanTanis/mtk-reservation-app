package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"reservation/internal/booking"
	"reservation/internal/db/store"
)

// writeServiceError maps booking errors to HTTP responses.
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *booking.ValidationError
	var ce *booking.ConflictError
	var cap *booking.CapacityError
	var te *booking.TransitionError
	switch {
	case errors.As(err, &ve):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "validation", "Lütfen işaretli alanları düzeltin.",
			map[string]any{"fields": ve.Fields})
	case errors.As(err, &ce):
		msg := "Seçilen masa az önce başka bir kayda verildi."
		if len(ce.TableCodes) > 0 {
			msg = "Masa " + strings.Join(ce.TableCodes, ", ") + " bu organizasyonda dolu."
		}
		writeErrorDetails(w, http.StatusConflict, "table_conflict", msg,
			map[string]any{"table_ids": ce.TableIDs, "table_codes": ce.TableCodes})
	case errors.As(err, &cap):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "capacity_short",
			"Seçilen masalar "+strconv.FormatInt(cap.Capacity, 10)+" kişilik, kayıt "+
				strconv.FormatInt(cap.PartySize, 10)+" kişi. Devam etmek için açıklama yazın.",
			map[string]any{"capacity": cap.Capacity, "party_size": cap.PartySize})
	case errors.As(err, &te):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "invalid_transition", "Bu durum değişikliği yapılamaz.",
			map[string]any{"from": te.From, "to": te.To})
	case errors.Is(err, booking.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Kayıt bulunamadı.")
	case errors.Is(err, booking.ErrEventNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Organizasyon bulunamadı.")
	case errors.Is(err, booking.ErrEventNotEmpty):
		writeError(w, http.StatusConflict, "event_not_empty", "Kaydı olan organizasyon silinemez. Kayıtlar (iptal edilenler dahil) misafir geçmişi olarak saklanır.")
	default:
		slog.Error("istek hatası", "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "Sunucu hatası")
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found", "Rezervasyon bulunamadı.")
		return 0, false
	}
	return id, true
}

type tableJSON struct {
	ID           int64   `json:"id"`
	Code         string  `json:"code"`
	Capacity     int64   `json:"capacity"`
	Shape        string  `json:"shape"`
	Cx           float64 `json:"cx"`
	Cy           float64 `json:"cy"`
	Width        float64 `json:"width"`
	Height       float64 `json:"height"`
	Rotation     float64 `json:"rotation"`
	GroupName    string  `json:"group_name"`
	Note         string  `json:"note"`
	IsActive     bool    `json:"is_active"`
	IsReservable bool    `json:"is_reservable"`
}

func toTableJSON(t store.RestaurantTable) tableJSON {
	return tableJSON{
		ID: t.ID, Code: t.Code, Capacity: t.Capacity, Shape: t.Shape,
		Cx: t.Cx, Cy: t.Cy, Width: t.Width, Height: t.Height, Rotation: t.Rotation,
		GroupName: t.GroupName, Note: t.Note, IsActive: t.IsActive == 1, IsReservable: t.IsReservable == 1,
	}
}

func (s *Server) handleListTables(w http.ResponseWriter, r *http.Request) {
	tables, err := store.New(s.db.R).ListTables(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	out := make([]tableJSON, len(tables))
	for i, t := range tables {
		out[i] = toTableJSON(t)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tables": out})
}

// ---- events

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	list, err := s.booking.ListEvents(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	total, err := s.reservableTableCount(r)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": list, "total_tables": total})
}

func (s *Server) reservableTableCount(r *http.Request) (int, error) {
	tables, err := store.New(s.db.R).ListTables(r.Context())
	n := 0
	for _, t := range tables {
		if t.IsActive == 1 && t.IsReservable == 1 {
			n++
		}
	}
	return n, err
}

func (s *Server) handleCreateEvent(w http.ResponseWriter, r *http.Request) {
	var in booking.EventInput
	if !readJSON(w, r, &in) {
		return
	}
	e, err := s.booking.CreateEvent(r.Context(), in)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) handleGetEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	d, err := s.booking.GetEvent(r.Context(), id)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleUpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in booking.EventInput
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.booking.UpdateEvent(r.Context(), id, in); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.booking.DeleteEvent(r.Context(), id); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- reservations

func (s *Server) handleCreateReservation(w http.ResponseWriter, r *http.Request) {
	eventID, ok := pathID(w, r)
	if !ok {
		return
	}
	var in booking.Input
	if !readJSON(w, r, &in) {
		return
	}
	res, err := s.booking.Create(r.Context(), currentUser(r).ID, eventID, in)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) handleGetReservation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := s.booking.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUpdateReservation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in booking.Input
	if !readJSON(w, r, &in) {
		return
	}
	if in.Status != "" {
		writeErrorDetails(w, http.StatusUnprocessableEntity, "validation", "Durum bu uçtan değiştirilemez.",
			map[string]any{"fields": map[string]string{"status": "Durum için /status ucunu kullanın."}})
		return
	}
	res, err := s.booking.Update(r.Context(), currentUser(r).ID, id, in)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleChangeStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Status booking.Status `json:"status"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	res, err := s.booking.ChangeStatus(r.Context(), currentUser(r).ID, id, body.Status)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

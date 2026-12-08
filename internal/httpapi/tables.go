package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"reservation/internal/booking"
	"reservation/internal/db/store"
)

const (
	planMaxX = 857
	planMaxY = 542
)

// layoutRequest is the body of PUT /api/tables/layout.
type layoutRequest struct {
	Tables []tableJSON `json:"tables"`
}

// normalizeRotation maps degrees into (-180, 180].
func normalizeRotation(deg float64) float64 {
	r := math.Mod(deg, 360)
	if r <= -180 {
		r += 360
	} else if r > 180 {
		r -= 360
	}
	return r
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// validateLayout trims and normalizes in place and returns per-field errors keyed
// "tables.<index>.<field>". existing is every table currently in the database.
func validateLayout(in []tableJSON, existing []store.RestaurantTable) map[string]string {
	errs := map[string]string{}
	key := func(i int, f string) string { return fmt.Sprintf("tables.%d.%s", i, f) }

	known := make(map[int64]bool, len(existing))
	for _, t := range existing {
		known[t.ID] = true
	}
	inRequest := map[int64]bool{}
	for i := range in {
		t := &in[i]
		if t.ID > 0 {
			if !known[t.ID] {
				errs[key(i, "id")] = "Masa bulunamadı."
			} else if inRequest[t.ID] {
				errs[key(i, "id")] = "Aynı masa birden fazla kez gönderildi."
			}
			inRequest[t.ID] = true
		}

		t.Code = strings.TrimSpace(t.Code)
		if n := utf8.RuneCountInString(t.Code); n < 1 || n > 10 {
			errs[key(i, "code")] = "Masa kodu 1–10 karakter olmalı."
		}
		if t.Capacity < 1 || t.Capacity > 30 {
			errs[key(i, "capacity")] = "Kapasite 1–30 olmalı."
		}
		if t.Shape != "rect" && t.Shape != "square" && t.Shape != "round" {
			errs[key(i, "shape")] = "Geçersiz şekil."
		}
		if !(t.Width >= 8 && t.Width <= 200) {
			errs[key(i, "width")] = "Boyut 8–200 olmalı."
		}
		if !(t.Height >= 8 && t.Height <= 200) {
			errs[key(i, "height")] = "Boyut 8–200 olmalı."
		}
		if !(t.Cx >= 0 && t.Cx <= planMaxX) {
			errs[key(i, "cx")] = "Masa planın dışında."
		}
		if !(t.Cy >= 0 && t.Cy <= planMaxY) {
			errs[key(i, "cy")] = "Masa planın dışında."
		}
		t.Rotation = normalizeRotation(t.Rotation)
		t.GroupName = strings.TrimSpace(t.GroupName)
		t.Note = strings.TrimSpace(t.Note)
		if utf8.RuneCountInString(t.GroupName) > 50 {
			errs[key(i, "group_name")] = "Çok uzun."
		}
		if utf8.RuneCountInString(t.Note) > 200 {
			errs[key(i, "note")] = "Çok uzun."
		}
	}

	// Code uniqueness across the final state.
	taken := map[string]bool{}
	for _, t := range existing {
		if !inRequest[t.ID] {
			taken[t.Code] = true
		}
	}
	for i, t := range in {
		if t.Code == "" {
			continue
		}
		if taken[t.Code] {
			if _, has := errs[key(i, "code")]; !has {
				errs[key(i, "code")] = "Bu kod başka bir masada kullanılıyor."
			}
		}
		taken[t.Code] = true
	}
	return errs
}

// saveLayout validates and applies the request in one write transaction.
func (s *Server) saveLayout(ctx context.Context, in []tableJSON) error {
	return s.db.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		existing, err := q.ListTables(ctx)
		if err != nil {
			return err
		}
		if errs := validateLayout(in, existing); len(errs) > 0 {
			return &booking.ValidationError{Fields: errs}
		}
		now := time.Now().Unix()

		// Free the codes first so swaps do not trip the UNIQUE constraint.
		for _, t := range in {
			if t.ID > 0 {
				if err := q.SetTableCodeTemp(ctx, t.ID); err != nil {
					return err
				}
			}
		}
		for _, t := range in {
			if t.ID <= 0 {
				continue
			}
			if err := q.UpdateTable(ctx, store.UpdateTableParams{
				Code: t.Code, Capacity: t.Capacity, Shape: t.Shape, Cx: t.Cx, Cy: t.Cy,
				Width: t.Width, Height: t.Height, Rotation: t.Rotation,
				GroupName: t.GroupName, Note: t.Note,
				IsActive: b2i(t.IsActive), IsReservable: b2i(t.IsReservable),
				UpdatedAt: now, ID: t.ID,
			}); err != nil {
				return err
			}
		}
		sort, err := q.MaxTableSortOrder(ctx)
		if err != nil {
			return err
		}
		for _, t := range in {
			if t.ID > 0 {
				continue
			}
			sort++
			if _, err := q.InsertTable(ctx, store.InsertTableParams{
				Code: t.Code, Capacity: t.Capacity, Shape: t.Shape, Cx: t.Cx, Cy: t.Cy,
				Width: t.Width, Height: t.Height, Rotation: t.Rotation,
				GroupName: t.GroupName, Note: t.Note,
				IsActive: b2i(t.IsActive), IsReservable: b2i(t.IsReservable),
				SortOrder: sort, CreatedAt: now, UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// PUT /api/tables/layout: bulk update/insert of tables from the floor-plan editor.
func (s *Server) handleSaveLayout(w http.ResponseWriter, r *http.Request) {
	var body layoutRequest
	if !readJSON(w, r, &body) {
		return
	}
	if len(body.Tables) == 0 {
		writeServiceError(w, r, &booking.ValidationError{Fields: map[string]string{"tables": "En az bir masa gerekli."}})
		return
	}
	if err := s.saveLayout(r.Context(), body.Tables); err != nil {
		writeServiceError(w, r, err)
		return
	}
	s.handleListTables(w, r)
}

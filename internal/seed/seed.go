// Package seed loads initial data. The table layout CSV is embedded in the binary so
// `app seed tables` works on a server that has no repo checkout.
package seed

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"reservation/internal/db"
	"reservation/internal/db/store"
)

// TablesCSV: code,capacity,shape,cx,cy,width,height,rotation,group,note
// Coordinates are measured off docs/reference/salon-kroki.jpg (857×542) and are
// meant to be fine-tuned in the floor-plan editor.
//
//go:embed masalar.csv
var TablesCSV string

var tablesHeader = []string{"code", "capacity", "shape", "cx", "cy", "width", "height", "rotation", "group", "note"}

// ParseTables reads and validates the CSV without touching the database.
func ParseTables(r io.Reader) ([]store.InsertTableIfMissingParams, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(tablesHeader)
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != strings.Join(tablesHeader, ",") {
		return nil, fmt.Errorf("başlık satırı %q olmalı", strings.Join(tablesHeader, ","))
	}

	seen := map[string]bool{}
	var out []store.InsertTableIfMissingParams
	for i, rec := range rows[1:] {
		line := i + 2
		p := store.InsertTableIfMissingParams{
			Code:      strings.TrimSpace(rec[0]),
			Shape:     strings.TrimSpace(rec[2]),
			GroupName: strings.TrimSpace(rec[8]),
			Note:      strings.TrimSpace(rec[9]),
			SortOrder: int64(i),
		}
		if p.Code == "" || seen[p.Code] {
			return nil, fmt.Errorf("satır %d: boş ya da tekrar eden masa kodu %q", line, p.Code)
		}
		seen[p.Code] = true

		capacity, err := strconv.ParseInt(rec[1], 10, 64)
		if err != nil || capacity <= 0 {
			return nil, fmt.Errorf("satır %d: geçersiz kapasite %q", line, rec[1])
		}
		p.Capacity = capacity

		nums := []*float64{&p.Cx, &p.Cy, &p.Width, &p.Height, &p.Rotation}
		for j, dst := range nums {
			v, err := strconv.ParseFloat(strings.TrimSpace(rec[3+j]), 64)
			if err != nil {
				return nil, fmt.Errorf("satır %d: %s sayı değil: %q", line, tablesHeader[3+j], rec[3+j])
			}
			*dst = v
		}
		out = append(out, p)
	}
	return out, nil
}

// Tables inserts every table whose code does not exist yet; existing rows (possibly
// edited in the floor-plan editor) are left alone. Returns how many were inserted.
func Tables(ctx context.Context, d *db.DB, r io.Reader) (int, error) {
	params, err := ParseTables(r)
	if err != nil {
		return 0, fmt.Errorf("masa CSV: %w", err)
	}
	now := time.Now().Unix()
	inserted := 0
	err = d.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		for _, p := range params {
			p.CreatedAt, p.UpdatedAt = now, now
			n, err := q.InsertTableIfMissing(ctx, p)
			if err != nil {
				return fmt.Errorf("masa %s: %w", p.Code, err)
			}
			inserted += int(n)
		}
		return nil
	})
	return inserted, err
}

package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type layoutTable struct {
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

func listTables(t *testing.T, h http.Handler, c *http.Cookie) []layoutTable {
	t.Helper()
	rec := do(h, req{method: "GET", path: "/api/tables", cookie: c})
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	var out struct{ Tables []layoutTable }
	decode(t, rec.Body, &out)
	return out.Tables
}

func findTable(ts []layoutTable, code string) layoutTable {
	for _, t := range ts {
		if t.Code == code {
			return t
		}
	}
	return layoutTable{}
}

func putLayout(h http.Handler, c *http.Cookie, tables ...layoutTable) (rec interface{ Bytes() []byte }, code int, body string) {
	b, _ := json.Marshal(map[string]any{"tables": tables})
	r := do(h, req{method: "PUT", path: "/api/tables/layout", body: string(b), cookie: c})
	return r.Body, r.Code, r.Body.String()
}

func fieldErrors(t *testing.T, body string) map[string]string {
	t.Helper()
	var e struct {
		Error struct {
			Code    string
			Details struct{ Fields map[string]string }
		}
	}
	if err := json.Unmarshal([]byte(body), &e); err != nil || e.Error.Code != "validation" {
		t.Fatalf("not a validation error: %s", body)
	}
	return e.Error.Details.Fields
}

func TestLayoutRequiresAuth(t *testing.T) {
	_, h := withUser(t)
	rec := do(h, req{method: "PUT", path: "/api/tables/layout", body: `{"tables":[]}`})
	if rec.Code != 401 {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestLayoutMoveTableKeepsCode(t *testing.T) {
	_, h, c := signedIn(t)
	tb := findTable(listTables(t, h, c), "30")
	tb.Cx, tb.Cy, tb.Rotation = 100, 200, 45
	rec, code, body := putLayout(h, c, tb)
	if code != 200 {
		t.Fatalf("put: %d %s", code, body)
	}
	var resp struct{ Tables []layoutTable }
	decode(t, rec, &resp)
	if len(resp.Tables) != 56 {
		t.Fatalf("response count %d", len(resp.Tables))
	}
	got := findTable(listTables(t, h, c), "30")
	if got.ID != tb.ID || got.Cx != 100 || got.Cy != 200 || got.Rotation != 45 {
		t.Fatalf("after move %+v", got)
	}
}

func TestLayoutInsertNewTable(t *testing.T) {
	_, h, c := signedIn(t)
	before := listTables(t, h, c)
	_, code, body := putLayout(h, c, layoutTable{Code: " X1 ", Capacity: 4, Shape: "round", Cx: 50, Cy: 60, Width: 40, Height: 40, IsActive: true, IsReservable: true})
	if code != 200 {
		t.Fatalf("put: %d %s", code, body)
	}
	after := listTables(t, h, c)
	if len(after) != len(before)+1 || len(after) != 57 {
		t.Fatalf("count %d", len(after))
	}
	n := after[len(after)-1]
	if n.Code != "X1" || n.ID == 0 || n.Shape != "round" {
		t.Fatalf("new table %+v", n)
	}
}

func TestLayoutSwapCodes(t *testing.T) {
	_, h, c := signedIn(t)
	ts := listTables(t, h, c)
	a, b := findTable(ts, "30"), findTable(ts, "21")
	a.Code, b.Code = "21", "30"
	if _, code, body := putLayout(h, c, a, b); code != 200 {
		t.Fatalf("swap: %d %s", code, body)
	}
	ts = listTables(t, h, c)
	if findTable(ts, "21").ID != a.ID || findTable(ts, "30").ID != b.ID {
		t.Fatal("codes not swapped")
	}
}

func TestLayoutDuplicateCode(t *testing.T) {
	_, h, c := signedIn(t)
	ts := listTables(t, h, c)
	a := findTable(ts, "30")
	a.Code = "21" // taken by an existing table not in the request
	_, code, body := putLayout(h, c, findTable(ts, "17"), a)
	if code != 422 {
		t.Fatalf("got %d %s", code, body)
	}
	if f := fieldErrors(t, body); f["tables.1.code"] != "Bu kod başka bir masada kullanılıyor." {
		t.Fatalf("fields %v", f)
	}
	// Nothing was written.
	if findTable(listTables(t, h, c), "30").ID != a.ID {
		t.Fatal("table 24 lost")
	}
	// Two new tables with the same code.
	n := layoutTable{Code: "Z", Capacity: 2, Shape: "rect", Cx: 1, Cy: 1, Width: 20, Height: 20}
	_, code, body = putLayout(h, c, n, n)
	if code != 422 || fieldErrors(t, body)["tables.1.code"] == "" {
		t.Fatalf("dup new: %d %s", code, body)
	}
}

func TestLayoutValidation(t *testing.T) {
	_, h, c := signedIn(t)
	a := findTable(listTables(t, h, c), "30")

	bad := a
	bad.Capacity = 0
	_, code, body := putLayout(h, c, bad)
	if code != 422 || fieldErrors(t, body)["tables.0.capacity"] != "Kapasite 1–30 olmalı." {
		t.Fatalf("capacity: %d %s", code, body)
	}

	bad = a
	bad.ID = 999999
	_, code, body = putLayout(h, c, bad)
	if code != 422 || fieldErrors(t, body)["tables.0.id"] != "Masa bulunamadı." {
		t.Fatalf("unknown id: %d %s", code, body)
	}

	bad = a
	bad.Cx, bad.Width, bad.Shape, bad.Note = 900, 5, "tri", strings.Repeat("a", 201)
	_, code, body = putLayout(h, c, bad)
	f := fieldErrors(t, body)
	if code != 422 || f["tables.0.cx"] == "" || f["tables.0.width"] == "" || f["tables.0.shape"] == "" || f["tables.0.note"] == "" {
		t.Fatalf("multi: %d %s", code, body)
	}

	if rec := do(h, req{method: "PUT", path: "/api/tables/layout", body: `{"tables":[]}`, cookie: c}); rec.Code != 422 {
		t.Fatalf("empty: %d", rec.Code)
	}
}

func TestLayoutRotationNormalized(t *testing.T) {
	_, h, c := signedIn(t)
	for in, want := range map[float64]float64{270: -90, -180: 180, 180: 180, 540: 180, -90: -90} {
		a := findTable(listTables(t, h, c), "30")
		a.Rotation = in
		if _, code, body := putLayout(h, c, a); code != 200 {
			t.Fatalf("rot %v: %d %s", in, code, body)
		}
		if got := findTable(listTables(t, h, c), "30").Rotation; got != want {
			t.Errorf("rotation %v → %v, want %v", in, got, want)
		}
	}
}

func TestLayoutLeavesOtherTablesUntouched(t *testing.T) {
	_, h, c := signedIn(t)
	before := listTables(t, h, c)
	a := findTable(before, "30")
	a.Cx = 10
	if _, code, body := putLayout(h, c, a); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	after := listTables(t, h, c)
	for i := range before {
		if before[i].ID == a.ID {
			continue
		}
		if before[i] != after[i] {
			t.Fatalf("table %s changed: %+v → %+v", before[i].Code, before[i], after[i])
		}
	}
}

func TestLayoutRenamedTableKeepsReservation(t *testing.T) {
	s, h, c := signedIn(t)
	t24 := tableID(t, s, "30")
	evID := newEventHTTP(t, h, c, "2026-12-08")
	rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/events/%d/reservations", evID), body: resBody(4, t24), cookie: c})
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	a := findTable(listTables(t, h, c), "30")
	a.Code = "24A"
	if _, code, body := putLayout(h, c, a); code != 200 {
		t.Fatalf("put: %d %s", code, body)
	}
	rec = do(h, req{method: "GET", path: fmt.Sprintf("/api/events/%d", evID), cookie: c})
	var list struct {
		Reservations []struct {
			Tables []struct {
				ID   int64
				Code string
			}
		}
	}
	decode(t, rec.Body, &list)
	if len(list.Reservations) != 1 || len(list.Reservations[0].Tables) != 1 ||
		list.Reservations[0].Tables[0].ID != t24 || list.Reservations[0].Tables[0].Code != "24A" {
		t.Fatalf("reservation tables: %s", rec.Body)
	}
}

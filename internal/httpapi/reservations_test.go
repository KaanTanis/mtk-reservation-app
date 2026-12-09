package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"reservation/internal/seed"
)

func signedIn(t *testing.T) (*Server, http.Handler, *http.Cookie) {
	t.Helper()
	s, h := withUser(t)
	if _, err := seed.Tables(t.Context(), s.db, strings.NewReader(seed.TablesCSV), false); err != nil {
		t.Fatal(err)
	}
	c := sessionCookie(t, do(h, req{method: "POST", path: "/api/login", body: loginBody(testEmail, testPassword)}))
	return s, h, c
}

func tableID(t *testing.T, s *Server, code string) int64 {
	var id int64
	if err := s.db.R.QueryRow(`SELECT id FROM restaurant_tables WHERE code = ?`, code).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

type eventJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Date string `json:"date"`
}

func newEventHTTP(t *testing.T, h http.Handler, c *http.Cookie, date string) int64 {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"name": "Kurumsal Yemek", "date": date})
	rec := do(h, req{method: "POST", path: "/api/events", body: string(b), cookie: c})
	if rec.Code != 201 {
		t.Fatalf("create event: %d %s", rec.Code, rec.Body)
	}
	var e eventJSON
	decode(t, rec.Body, &e)
	return e.ID
}

func resBody(party int, tableIDs ...int64) string {
	b, _ := json.Marshal(map[string]any{
		"guest_name": "Ahmet Yılmaz", "guest_phone": "0532 123 45 67", "party_size": party,
		"table_ids": tableIDs,
	})
	return string(b)
}

func decode(t *testing.T, rec interface{ Bytes() []byte }, v any) {
	t.Helper()
	if err := json.Unmarshal(rec.Bytes(), v); err != nil {
		t.Fatalf("decode: %v (%s)", err, rec.Bytes())
	}
}

func TestReservationEndpointsRequireAuth(t *testing.T) {
	_, h := withUser(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/tables"},
		{"GET", "/api/events"},
		{"POST", "/api/events"},
		{"GET", "/api/events/1"},
		{"PUT", "/api/events/1"},
		{"DELETE", "/api/events/1"},
		{"POST", "/api/events/1/reservations"},
		{"GET", "/api/reservations/1"},
		{"PUT", "/api/reservations/1"},
		{"POST", "/api/reservations/1/status"},
	} {
		if rec := do(h, req{method: c.method, path: c.path, body: "{}"}); rec.Code != 401 {
			t.Errorf("%s %s: %d", c.method, c.path, rec.Code)
		}
	}
}

func TestEventFlowOverHTTP(t *testing.T) {
	s, h, c := signedIn(t)
	t24, t25 := tableID(t, s, "30"), tableID(t, s, "31")

	// Event creation: 201 with its fields, 422 on bad input.
	rec := do(h, req{method: "POST", path: "/api/events", body: `{"name":"","date":"nope"}`, cookie: c})
	var bad struct {
		Error struct {
			Code    string
			Details struct{ Fields map[string]string }
		}
	}
	decode(t, rec.Body, &bad)
	if rec.Code != 422 || bad.Error.Code != "validation" || bad.Error.Details.Fields["name"] == "" || bad.Error.Details.Fields["date"] == "" {
		t.Fatalf("event validation: %d %s", rec.Code, rec.Body)
	}
	evID := newEventHTTP(t, h, c, "2026-12-31")
	evPath := fmt.Sprintf("/api/events/%d", evID)

	// Reservation: 201 and JSON shape; default status is option.
	rec = do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(4, t24), cookie: c})
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var created struct {
		ID            int64  `json:"id"`
		EventID       int64  `json:"event_id"`
		GuestName     string `json:"guest_name"`
		Phone         string `json:"phone_normalized"`
		PartySize     int64  `json:"party_size"`
		Status        string `json:"status"`
		TotalCapacity int64  `json:"total_capacity"`
		Tables        []struct {
			ID       int64
			Code     string
			Capacity int64
		}
	}
	decode(t, rec.Body, &created)
	if created.ID == 0 || created.EventID != evID || created.Status != "option" || created.GuestName != "Ahmet Yılmaz" ||
		created.Phone != "+905321234567" || created.PartySize != 4 || created.TotalCapacity != 4 ||
		len(created.Tables) != 1 || created.Tables[0].Code != "30" || created.Tables[0].ID != t24 {
		t.Fatalf("created %+v", created)
	}

	// 409 with the conflicting table codes.
	rec = do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(4, t24), cookie: c})
	if rec.Code != 409 {
		t.Fatalf("conflict: %d %s", rec.Code, rec.Body)
	}
	var conflict struct {
		Error struct {
			Code    string
			Message string
			Details struct {
				TableCodes []string `json:"table_codes"`
				TableIDs   []int64  `json:"table_ids"`
			}
		}
	}
	decode(t, rec.Body, &conflict)
	if conflict.Error.Code != "table_conflict" || len(conflict.Error.Details.TableCodes) != 1 || conflict.Error.Details.TableCodes[0] != "30" ||
		len(conflict.Error.Details.TableIDs) != 1 || conflict.Error.Details.TableIDs[0] != t24 || !strings.Contains(conflict.Error.Message, "30") {
		t.Fatalf("conflict body %s", rec.Body)
	}

	// The same table in another event is fine.
	other := newEventHTTP(t, h, c, "2027-01-15")
	if rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/events/%d/reservations", other), body: resBody(4, t24), cookie: c}); rec.Code != 201 {
		t.Fatalf("other event: %d %s", rec.Code, rec.Body)
	}

	// 422 validation with per-field messages.
	rec = do(h, req{method: "POST", path: evPath + "/reservations", body: `{"guest_name":"","guest_phone":"x","party_size":0,"table_ids":[]}`, cookie: c})
	var invalid struct {
		Error struct {
			Code    string
			Details struct{ Fields map[string]string }
		}
	}
	decode(t, rec.Body, &invalid)
	f := invalid.Error.Details.Fields
	if rec.Code != 422 || invalid.Error.Code != "validation" || f["guest_name"] == "" || f["guest_phone"] == "" || f["party_size"] == "" || f["table_ids"] == "" {
		t.Fatalf("validation: %d %s", rec.Code, rec.Body)
	}

	// 422 capacity_short.
	t16 := tableID(t, s, "21")
	rec = do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(3, t16), cookie: c})
	if rec.Code != 422 || errorCode(rec) != "capacity_short" {
		t.Fatalf("capacity: %d %s", rec.Code, rec.Body)
	}

	// Unknown event, and a malformed id.
	if rec := do(h, req{method: "POST", path: "/api/events/99999/reservations", body: resBody(4, t25), cookie: c}); rec.Code != 404 || errorCode(rec) != "not_found" {
		t.Fatalf("unknown event: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "GET", path: "/api/events/99999", cookie: c}); rec.Code != 404 {
		t.Fatalf("get unknown event: %d", rec.Code)
	}
	if rec := do(h, req{method: "GET", path: "/api/events/abc", cookie: c}); rec.Code != 404 {
		t.Fatalf("bad event id: %d", rec.Code)
	}

	// Get one reservation.
	resPath := fmt.Sprintf("/api/reservations/%d", created.ID)
	if rec := do(h, req{method: "GET", path: resPath, cookie: c}); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"guest_name":"Ahmet Yılmaz"`) {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "GET", path: "/api/reservations/999999", cookie: c}); rec.Code != 404 {
		t.Fatalf("missing: %d", rec.Code)
	}

	// PUT must not change status; without status it updates.
	withStatus := strings.TrimSuffix(resBody(4, t24), "}") + `,"status":"cancelled"}`
	if rec := do(h, req{method: "PUT", path: resPath, body: withStatus, cookie: c}); rec.Code != 422 || errorCode(rec) != "validation" {
		t.Fatalf("put with status: %d %s", rec.Code, rec.Body)
	}
	rec = do(h, req{method: "PUT", path: resPath, body: resBody(4, t24, t25), cookie: c})
	if rec.Code != 200 || strings.Count(rec.Body.String(), `"code":`) != 2 {
		t.Fatalf("put: %d %s", rec.Code, rec.Body)
	}

	// Status flow: option -> confirmed -> option -> cancelled; cancelled is final.
	statusPath := resPath + "/status"
	for _, to := range []string{"confirmed", "option", "confirmed", "cancelled"} {
		rec := do(h, req{method: "POST", path: statusPath, body: `{"status":"` + to + `"}`, cookie: c})
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"`+to+`"`) {
			t.Fatalf("to %s: %d %s", to, rec.Code, rec.Body)
		}
	}
	rec = do(h, req{method: "POST", path: statusPath, body: `{"status":"option"}`, cookie: c})
	var tr struct {
		Error struct {
			Code    string
			Details struct{ From, To string }
		}
	}
	decode(t, rec.Body, &tr)
	if rec.Code != 422 || tr.Error.Code != "invalid_transition" || tr.Error.Details.From != "cancelled" || tr.Error.Details.To != "option" {
		t.Fatalf("cancelled->option: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "POST", path: statusPath, body: `{"status":"completed"}`, cookie: c}); rec.Code != 422 {
		t.Fatalf("unknown status: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "POST", path: "/api/reservations/999999/status", body: `{"status":"confirmed"}`, cookie: c}); rec.Code != 404 {
		t.Fatalf("status of missing: %d", rec.Code)
	}

	// Cancelling freed the tables: a new booking on them works.
	if rec := do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(4, t24), cookie: c}); rec.Code != 201 {
		t.Fatalf("rebook after cancel: %d %s", rec.Code, rec.Body)
	}

	if rec := do(h, req{method: "GET", path: "/api/tables", cookie: c}); rec.Code != 200 || strings.Count(rec.Body.String(), `"cx"`) != 56 {
		t.Fatalf("tables: %d", rec.Code)
	}
}

func TestEventDetailAndList(t *testing.T) {
	s, h, c := signedIn(t)
	t24, t25, t26, t27 := tableID(t, s, "30"), tableID(t, s, "31"), tableID(t, s, "32"), tableID(t, s, "33")
	evID := newEventHTTP(t, h, c, "2026-12-31")
	evPath := fmt.Sprintf("/api/events/%d", evID)

	create := func(party int, tables ...int64) int64 {
		rec := do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(party, tables...), cookie: c})
		if rec.Code != 201 {
			t.Fatalf("create: %d %s", rec.Code, rec.Body)
		}
		var r struct{ ID int64 }
		decode(t, rec.Body, &r)
		return r.ID
	}
	setStatus := func(id int64, st string) {
		if rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/reservations/%d/status", id), body: `{"status":"` + st + `"}`, cookie: c}); rec.Code != 200 {
			t.Fatalf("status %s: %d %s", st, rec.Code, rec.Body)
		}
	}
	a := create(4, t24)
	b := create(6, t25, t26)
	cc := create(3, t27)
	setStatus(b, "confirmed")
	setStatus(cc, "cancelled")

	rec := do(h, req{method: "GET", path: evPath, cookie: c})
	var d struct {
		Reservations []struct {
			ID     int64
			Status string
			Tables []struct{ Code string }
		}
		Occupancy map[string]int64
	}
	var raw struct {
		Event struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Date        string `json:"date"`
			Bookings    int64  `json:"bookings"`
			Confirmed   int64  `json:"confirmed"`
			Guests      int64  `json:"guests"`
			TablesTaken int64  `json:"tables_taken"`
		} `json:"event"`
	}
	decode(t, rec.Body, &d)
	decode(t, rec.Body, &raw)
	if rec.Code != 200 || raw.Event.ID != evID || raw.Event.Name != "Kurumsal Yemek" || raw.Event.Date != "2026-12-31" ||
		raw.Event.Bookings != 2 || raw.Event.Confirmed != 1 || raw.Event.Guests != 10 || raw.Event.TablesTaken != 3 {
		t.Fatalf("event %d %s", rec.Code, rec.Body)
	}
	if len(d.Reservations) != 3 {
		t.Fatalf("reservations (cancelled included): %d", len(d.Reservations))
	}
	for _, r := range d.Reservations {
		if r.ID == cc && (r.Status != "cancelled" || len(r.Tables) != 1 || r.Tables[0].Code != "33") {
			t.Errorf("cancelled reservation: %+v", r)
		}
	}
	wantOcc := map[string]int64{fmt.Sprint(t24): a, fmt.Sprint(t25): b, fmt.Sprint(t26): b}
	if len(d.Occupancy) != 3 {
		t.Fatalf("occupancy %v", d.Occupancy)
	}
	for k, v := range wantOcc {
		if d.Occupancy[k] != v {
			t.Fatalf("occupancy %v, want %v", d.Occupancy, wantOcc)
		}
	}

	// List: counts and total_tables.
	rec = do(h, req{method: "GET", path: "/api/events", cookie: c})
	var list struct {
		Events []struct {
			ID          int64 `json:"id"`
			Bookings    int64 `json:"bookings"`
			Confirmed   int64 `json:"confirmed"`
			Guests      int64 `json:"guests"`
			TablesTaken int64 `json:"tables_taken"`
		} `json:"events"`
		TotalTables int `json:"total_tables"`
	}
	decode(t, rec.Body, &list)
	if rec.Code != 200 || list.TotalTables != 56 || len(list.Events) != 1 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if e := list.Events[0]; e.ID != evID || e.Bookings != 2 || e.Confirmed != 1 || e.Guests != 10 || e.TablesTaken != 3 {
		t.Fatalf("list event %+v", e)
	}
}

func TestEventUpdateAndDelete(t *testing.T) {
	s, h, c := signedIn(t)
	evID := newEventHTTP(t, h, c, "2026-12-31")
	evPath := fmt.Sprintf("/api/events/%d", evID)

	if rec := do(h, req{method: "PUT", path: evPath, body: `{"name":"Yeni Ad","date":"2027-02-01"}`, cookie: c}); rec.Code != 204 {
		t.Fatalf("put event: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "GET", path: evPath, cookie: c}); !strings.Contains(rec.Body.String(), `"name":"Yeni Ad"`) || !strings.Contains(rec.Body.String(), `"2027-02-01"`) {
		t.Fatalf("after put: %s", rec.Body)
	}
	if rec := do(h, req{method: "PUT", path: evPath, body: `{"name":"","date":"x"}`, cookie: c}); rec.Code != 422 {
		t.Fatalf("put invalid: %d", rec.Code)
	}
	if rec := do(h, req{method: "PUT", path: "/api/events/99999", body: `{"name":"A","date":"2027-02-01"}`, cookie: c}); rec.Code != 404 {
		t.Fatalf("put unknown: %d", rec.Code)
	}

	// A cancelled reservation still blocks deletion.
	rec := do(h, req{method: "POST", path: evPath + "/reservations", body: resBody(4, tableID(t, s, "30")), cookie: c})
	var r struct{ ID int64 }
	decode(t, rec.Body, &r)
	do(h, req{method: "POST", path: fmt.Sprintf("/api/reservations/%d/status", r.ID), body: `{"status":"cancelled"}`, cookie: c})
	rec = do(h, req{method: "DELETE", path: evPath, cookie: c})
	if rec.Code != 409 || errorCode(rec) != "event_not_empty" {
		t.Fatalf("delete non-empty: %d %s", rec.Code, rec.Body)
	}

	empty := newEventHTTP(t, h, c, "2027-03-03")
	emptyPath := fmt.Sprintf("/api/events/%d", empty)
	if rec := do(h, req{method: "DELETE", path: emptyPath, cookie: c}); rec.Code != 204 {
		t.Fatalf("delete empty: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, req{method: "GET", path: emptyPath, cookie: c}); rec.Code != 404 {
		t.Fatalf("get deleted: %d", rec.Code)
	}
	if rec := do(h, req{method: "DELETE", path: emptyPath, cookie: c}); rec.Code != 404 {
		t.Fatalf("delete again: %d", rec.Code)
	}
}

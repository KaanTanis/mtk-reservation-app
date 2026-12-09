package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

type publicEventOut struct {
	Venue  string            `json:"venue"`
	Event  map[string]string `json:"event"`
	Tables []map[string]any  `json:"tables"`
}

// eventToken reads the customer-facing code the way the staff screen gets it.
func eventToken(t *testing.T, h http.Handler, c *http.Cookie, eventID int64) string {
	t.Helper()
	rec := do(h, req{method: "GET", path: fmt.Sprintf("/api/events/%d", eventID), cookie: c})
	var d struct {
		Event struct {
			PublicToken string `json:"public_token"`
		} `json:"event"`
	}
	decode(t, rec.Body, &d)
	if len(d.Event.PublicToken) < 32 {
		t.Fatalf("no public token: %s", rec.Body)
	}
	return d.Event.PublicToken
}

func publicEvent(h http.Handler, token string) *httptest.ResponseRecorder {
	return do(h, req{method: "GET", path: "/api/public/events/" + token})
}

func TestPublicEventShowsTakenTablesOnly(t *testing.T) {
	s, h, c := signedIn(t)
	date := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	evID := newEventHTTP(t, h, c, date)
	token := eventToken(t, h, c, evID)

	book := func(status string, party int, tbl string) int64 {
		body := fmt.Sprintf(`{"guest_name":"Gizli Misafir","guest_phone":"0532 111 22 33","party_size":%d,"table_ids":[%d],"status":%q,"public_note":"HERKESE-NOT","internal_note":"GIZLI-NOT"}`, party, tableID(t, s, tbl), status)
		rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/events/%d/reservations", evID), body: body, cookie: c})
		if rec.Code != 201 {
			t.Fatalf("create: %d %s", rec.Code, rec.Body)
		}
		var r struct {
			ID int64 `json:"id"`
		}
		decode(t, rec.Body, &r)
		return r.ID
	}
	book("option", 4, "30")
	book("confirmed", 4, "40")
	cancelled := book("confirmed", 4, "50")
	if rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/reservations/%d/status", cancelled), body: `{"status":"cancelled"}`, cookie: c}); rec.Code != 200 {
		t.Fatalf("cancel: %d %s", rec.Code, rec.Body)
	}
	if _, err := s.db.W.Exec(`UPDATE restaurant_tables SET is_reservable = 0 WHERE code = '1'`); err != nil {
		t.Fatal(err)
	}

	rec := publicEvent(h, token)
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	body := rec.Body.String()
	for _, secret := range []string{"Gizli", "0532", "HERKESE-NOT", "GIZLI-NOT", "option", "confirmed", "reservation", "internal"} {
		if strings.Contains(body, secret) {
			t.Fatalf("public event leaks %q: %s", secret, body)
		}
	}
	var out publicEventOut
	decode(t, rec.Body, &out)
	if out.Event["date"] != date || len(out.Event) != 2 {
		t.Fatalf("event %v", out.Event)
	}
	if len(out.Tables) != 56 {
		t.Fatalf("tables %d", len(out.Tables))
	}
	want := []string{"capacity", "code", "cx", "cy", "height", "rotation", "shape", "taken", "width"}
	taken := map[string]bool{}
	for _, tb := range out.Tables {
		if !slices.Equal(keysOf(tb), want) {
			t.Fatalf("keys %v", keysOf(tb))
		}
		taken[tb["code"].(string)] = tb["taken"].(bool)
	}
	// option and confirmed hold the table, a cancelled booking does not, a table not for sale is taken.
	if !taken["30"] || !taken["40"] || taken["50"] || !taken["1"] || taken["31"] {
		t.Fatalf("taken: 30=%v 40=%v 50=%v 1=%v 31=%v", taken["30"], taken["40"], taken["50"], taken["1"], taken["31"])
	}

	// Another event's availability is separate.
	other := newEventHTTP(t, h, c, date)
	var out2 publicEventOut
	decode(t, publicEvent(h, eventToken(t, h, c, other)).Body, &out2)
	for _, tb := range out2.Tables {
		if tb["code"] == "30" && tb["taken"].(bool) {
			t.Fatal("table 30 taken in an empty event")
		}
	}
	if eventToken(t, h, c, other) == token {
		t.Fatal("events share a token")
	}
}

func TestPublicEventUnknownBadAndExpired(t *testing.T) {
	s, h, c := signedIn(t)
	for name, tok := range map[string]string{
		"unknown":   unknownToken,
		"too short": "abc",
		"too long":  strings.Repeat("a", 80),
	} {
		if rec := publicEvent(h, tok); rec.Code != 404 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	// 30 days after the event the link stops, like guest links.
	old := newEventHTTP(t, h, c, time.Now().AddDate(0, 0, -40).Format("2006-01-02"))
	if rec := publicEvent(h, eventToken(t, h, c, old)); rec.Code != 404 {
		t.Errorf("expired: %d", rec.Code)
	}
	recent := newEventHTTP(t, h, c, time.Now().AddDate(0, 0, -5).Format("2006-01-02"))
	if rec := publicEvent(h, eventToken(t, h, c, recent)); rec.Code != 200 {
		t.Errorf("recent: %d", rec.Code)
	}
	// the code is stored as given (no hashing needed for a capability that only shows availability)
	var n int
	s.db.R.QueryRow(`SELECT COUNT(*) FROM events WHERE public_token = ''`).Scan(&n)
	if n != 0 {
		t.Errorf("%d events without a token", n)
	}
}

func TestEventListHasNoTokensAndLogsHideThem(t *testing.T) {
	_, h, c := signedIn(t)
	newEventHTTP(t, h, c, "2030-01-01")
	if rec := do(h, req{method: "GET", path: "/api/events", cookie: c}); strings.Contains(rec.Body.String(), "public_token") {
		t.Errorf("list exposes tokens: %s", rec.Body)
	}
	for _, p := range []string{"/salon/abcdef0123456789abcdef0123456789", "/api/public/events/abcdef0123456789abcdef0123456789"} {
		if got := redactPath(p); strings.Contains(got, "abcdef") {
			t.Errorf("redactPath(%q) = %q", p, got)
		}
	}
	if redactPath("/salon") != "/salon" {
		t.Errorf("redactPath changed /salon")
	}
}

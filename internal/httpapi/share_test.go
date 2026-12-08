package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"reservation/internal/auth"
)

const unknownToken = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" // valid shape, never issued

func createRes(t *testing.T, s *Server, h http.Handler, c *http.Cookie, date, tbl string) int64 {
	t.Helper()
	evID := newEventHTTP(t, h, c, date)
	b, _ := json.Marshal(map[string]any{
		"guest_name": "Ahmet Yılmaz", "guest_phone": "0532 123 45 67", "party_size": 4,
		"table_ids":   []int64{tableID(t, s, tbl)},
		"public_note": "Doğum günü", "internal_note": "GIZLI-NOT",
	})
	rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/events/%d/reservations", evID), body: string(b), cookie: c})
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var r struct {
		ID int64 `json:"id"`
	}
	decode(t, rec.Body, &r)
	return r.ID
}

// newShare creates a link and returns its plain token.
func newShare(t *testing.T, h http.Handler, c *http.Cookie, id int64) string {
	t.Helper()
	rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/reservations/%d/share", id), cookie: c})
	if rec.Code != 200 {
		t.Fatalf("create share: %d %s", rec.Code, rec.Body)
	}
	var out struct {
		URL       string `json:"url"`
		CreatedAt string `json:"created_at"`
	}
	decode(t, rec.Body, &out)
	i := strings.Index(out.URL, "/r/")
	if i < 0 || out.CreatedAt == "" {
		t.Fatalf("bad response %s", rec.Body)
	}
	return out.URL[i+3:]
}

func publicGet(h http.Handler, token string) *httptest.ResponseRecorder {
	return do(h, req{method: "GET", path: "/api/public/r/" + token})
}

func keysOf(m map[string]any) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

func TestShareStaffRequiresAuthAndReservation(t *testing.T) {
	_, h, c := signedIn(t)
	for _, m := range []string{"GET", "POST", "DELETE"} {
		if rec := do(h, req{method: m, path: "/api/reservations/1/share"}); rec.Code != 401 {
			t.Errorf("%s without session: %d", m, rec.Code)
		}
		rec := do(h, req{method: m, path: "/api/reservations/999/share", cookie: c})
		if rec.Code != 404 || errorCode(rec) != "not_found" {
			t.Errorf("%s unknown reservation: %d %s", m, rec.Code, rec.Body)
		}
	}
}

func TestPublicShareExposesOnlyAllowedFields(t *testing.T) {
	s, h, c := signedIn(t)
	id := createRes(t, s, h, c, "2026-12-08", "24")
	tok := newShare(t, h, c, id)

	rec := publicGet(h, tok)
	if rec.Code != 200 {
		t.Fatalf("public: %d %s", rec.Code, rec.Body)
	}
	var m map[string]any
	decode(t, rec.Body, &m)
	want := []string{"date", "event", "guest_name", "party_size", "public_note", "status", "tables", "venue"}
	if got := keysOf(m); !slices.Equal(got, want) {
		t.Fatalf("keys %v, want %v", got, want)
	}
	if m["guest_name"] != "Ahmet Y." || m["date"] != "2026-12-08" || m["event"] != "Kurumsal Yemek" ||
		m["status"] != "option" || m["public_note"] != "Doğum günü" || m["party_size"] != float64(4) {
		t.Fatalf("body %v", m)
	}
	tables := m["tables"].([]any)
	if len(tables) != 1 || !slices.Equal(keysOf(tables[0].(map[string]any)), []string{"capacity", "code"}) {
		t.Fatalf("tables %v", tables)
	}
	for _, banned := range []string{"532", "GIZLI-NOT", "Yılmaz"} {
		if strings.Contains(rec.Body.String(), banned) {
			t.Errorf("leaks %q", banned)
		}
	}
	for k, v := range map[string]string{
		"X-Robots-Tag": "noindex, nofollow, noarchive", "Referrer-Policy": "no-referrer", "Cache-Control": "no-store",
	} {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("%s = %q", k, got)
		}
	}
}

func TestShareTokenStoredOnlyAsHash(t *testing.T) {
	s, h, c := signedIn(t)
	tok := newShare(t, h, c, createRes(t, s, h, c, "2026-12-08", "24"))

	rows, err := s.db.R.Query(`SELECT * FROM share_tokens`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	n := 0
	foundHash := false
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		n++
		for _, v := range vals {
			str := fmt.Sprint(v)
			if strings.Contains(str, tok) {
				t.Fatalf("plain token stored in %v", vals)
			}
			if str == auth.HashToken(tok) {
				foundHash = true
			}
		}
	}
	if n != 1 || !foundHash {
		t.Fatalf("rows=%d hash=%v", n, foundHash)
	}
}

func TestShareRegenerateRevokeAndStatus(t *testing.T) {
	s, h, c := signedIn(t)
	id := createRes(t, s, h, c, "2026-12-08", "24")
	path := fmt.Sprintf("/api/reservations/%d/share", id)

	var st struct {
		Active         bool    `json:"active"`
		CreatedAt      *string `json:"created_at"`
		LastAccessedAt *string `json:"last_accessed_at"`
	}
	rec := do(h, req{method: "GET", path: path, cookie: c})
	decode(t, rec.Body, &st)
	if rec.Code != 200 || st.Active || st.CreatedAt != nil || st.LastAccessedAt != nil || !strings.Contains(rec.Body.String(), `"created_at":null`) {
		t.Fatalf("initial status %d %s", rec.Code, rec.Body)
	}

	old := newShare(t, h, c, id)
	rec = do(h, req{method: "GET", path: path, cookie: c})
	st.CreatedAt = nil
	decode(t, rec.Body, &st)
	if !st.Active || st.CreatedAt == nil || st.LastAccessedAt != nil || strings.Contains(rec.Body.String(), old) {
		t.Fatalf("active status %s", rec.Body)
	}

	if rec := publicGet(h, old); rec.Code != 200 {
		t.Fatalf("view: %d", rec.Code)
	}
	rec = do(h, req{method: "GET", path: path, cookie: c})
	st.LastAccessedAt = nil
	decode(t, rec.Body, &st)
	if st.LastAccessedAt == nil {
		t.Fatalf("last_accessed_at not set: %s", rec.Body)
	}

	fresh := newShare(t, h, c, id)
	if fresh == old {
		t.Fatal("token reused")
	}
	if rec := publicGet(h, old); rec.Code != 404 {
		t.Errorf("old link after regenerate: %d", rec.Code)
	}
	if rec := publicGet(h, fresh); rec.Code != 200 {
		t.Errorf("new link: %d", rec.Code)
	}

	if rec := do(h, req{method: "DELETE", path: path, cookie: c}); rec.Code != 204 {
		t.Fatalf("delete: %d", rec.Code)
	}
	if rec := do(h, req{method: "DELETE", path: path, cookie: c}); rec.Code != 204 {
		t.Fatalf("delete again: %d", rec.Code)
	}
	if rec := publicGet(h, fresh); rec.Code != 404 {
		t.Errorf("after delete: %d", rec.Code)
	}
	rec = do(h, req{method: "GET", path: path, cookie: c})
	st.Active = true
	decode(t, rec.Body, &st)
	if st.Active {
		t.Errorf("status after delete: %s", rec.Body)
	}
}

func TestShareCancelledStillWorks(t *testing.T) {
	s, h, c := signedIn(t)
	id := createRes(t, s, h, c, "2026-12-08", "24")
	tok := newShare(t, h, c, id)
	rec := do(h, req{method: "POST", path: fmt.Sprintf("/api/reservations/%d/status", id), body: `{"status":"cancelled"}`, cookie: c})
	if rec.Code != 200 {
		t.Fatalf("cancel: %d %s", rec.Code, rec.Body)
	}
	rec = publicGet(h, tok)
	var m map[string]any
	decode(t, rec.Body, &m)
	if rec.Code != 200 || m["status"] != "cancelled" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestShareExpiresThirtyDaysAfterEvent(t *testing.T) {
	s, h, c := signedIn(t)
	// Fixed "now" at noon Istanbul time.
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, s.cfg.Location)
	s.booking.Now = func() time.Time { return now }

	for _, tc := range []struct {
		date string
		want int
	}{
		{"2026-12-08", 200}, // today
		{"2026-11-08", 200}, // exactly 30 days ago
		{"2026-11-07", 404}, // 31 days ago
		{"2026-01-01", 404},
		{"2027-01-01", 200}, // future
	} {
		tok := newShare(t, h, c, createRes(t, s, h, c, tc.date, "24"))
		rec := publicGet(h, tok)
		if rec.Code != tc.want {
			t.Errorf("event on %s: %d, want %d (%s)", tc.date, rec.Code, tc.want, rec.Body)
		}
		if tc.want == 404 && errorCode(rec) != "not_found" {
			t.Errorf("event on %s: %s", tc.date, rec.Body)
		}
	}
}

func TestPublicMalformedTokenSameAs404(t *testing.T) {
	_, h, _ := signedIn(t)
	want := publicGet(h, unknownToken)
	if want.Code != 404 || !strings.Contains(want.Body.String(), "Bu link geçersiz ya da süresi dolmuş.") {
		t.Fatalf("unknown: %d %s", want.Code, want.Body)
	}
	for _, bad := range []string{"abc", strings.Repeat("A", 42), strings.Repeat("A", 44), strings.Repeat("A", 42) + "!", strings.Repeat("A", 42) + "ı", strings.Repeat("A", 42) + "+"} {
		rec := publicGet(h, bad)
		if rec.Code != 404 || rec.Body.String() != want.Body.String() {
			t.Errorf("%q: %d %s", bad, rec.Code, rec.Body)
		}
		if rec.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
			t.Errorf("%q: missing robots header", bad)
		}
	}
}

func TestSPAShareRouteNotIndexed(t *testing.T) {
	h := spaHandler(fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/r/abc", nil))
	if rec.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("headers %v", rec.Header())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/plan", nil))
	if rec.Header().Get("Referrer-Policy") != "" {
		t.Fatalf("non-share path got Referrer-Policy")
	}
}

func TestPublicFloorPlan(t *testing.T) {
	s, h, _ := signedIn(t)
	if _, err := s.db.W.Exec(`UPDATE restaurant_tables SET is_active = 0 WHERE code = '24'`); err != nil {
		t.Fatal(err)
	}
	var total int
	if err := s.db.R.QueryRow(`SELECT COUNT(*) FROM restaurant_tables WHERE is_active = 1`).Scan(&total); err != nil {
		t.Fatal(err)
	}
	rec := do(h, req{method: "GET", path: "/api/public/floor-plan"})
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "public, max-age=300" ||
		rec.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	var out struct {
		Venue  string           `json:"venue"`
		Tables []map[string]any `json:"tables"`
	}
	decode(t, rec.Body, &out)
	if len(out.Tables) != total || total != 54 {
		t.Fatalf("tables %d (active %d)", len(out.Tables), total)
	}
	want := []string{"capacity", "code", "cx", "cy", "height", "rotation", "shape", "width"}
	for _, tb := range out.Tables {
		if !slices.Equal(keysOf(tb), want) {
			t.Fatalf("keys %v", keysOf(tb))
		}
		if tb["code"] == "24" {
			t.Fatal("inactive table listed")
		}
	}
}

func TestPublicFloorPlanAllTables(t *testing.T) {
	_, h, _ := signedIn(t)
	var out struct{ Tables []any }
	decode(t, do(h, req{method: "GET", path: "/api/public/floor-plan"}).Body, &out)
	if len(out.Tables) != 55 {
		t.Fatalf("got %d tables", len(out.Tables))
	}
}

func TestPublicRateLimit(t *testing.T) {
	_, h, _ := signedIn(t)
	for i := range 30 {
		if rec := do(h, req{method: "GET", path: "/api/public/r/" + unknownToken, remote: "203.0.113.9:1"}); rec.Code != 404 {
			t.Fatalf("request %d: %d", i+1, rec.Code)
		}
	}
	if rec := do(h, req{method: "GET", path: "/api/public/r/" + unknownToken, remote: "203.0.113.9:1"}); rec.Code != 429 {
		t.Fatalf("31st: %d", rec.Code)
	}
	if rec := do(h, req{method: "GET", path: "/api/public/floor-plan", remote: "203.0.113.10:1"}); rec.Code != 200 {
		t.Fatalf("other ip: %d", rec.Code)
	}
}

func TestMinimizeName(t *testing.T) {
	for in, want := range map[string]string{
		"Ahmet Yılmaz":     "Ahmet Y.",
		"Şule Işık":        "Şule I.",
		"ahmet can yılmaz": "ahmet can Y.",
		"Cem":              "Cem",
		"  Ali   Veli ":    "Ali V.",
		"Ali iplik":        "Ali İ.",
		"":                 "",
	} {
		if got := minimizeName(in); got != want {
			t.Errorf("minimizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

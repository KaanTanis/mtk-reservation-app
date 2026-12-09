package seed_test

import (
	"strings"
	"testing"

	"reservation/internal/db"
	"reservation/internal/db/store"
	"reservation/internal/seed"
)

// The sketch was counted by hand: 17×2 + 23×4 + 15×6 + 1×8 = 56 tables (docs/PLAN.md).
func TestEmbeddedCSVMatchesCustomerInventory(t *testing.T) {
	tables, err := seed.ParseTables(strings.NewReader(seed.TablesCSV))
	if err != nil {
		t.Fatal(err)
	}
	byCap := map[int64]int{}
	for _, tb := range tables {
		byCap[tb.Capacity]++
		if tb.Cx < 0 || tb.Cx > 857 || tb.Cy < 0 || tb.Cy > 542 {
			t.Errorf("masa %s krokinin dışında: (%v,%v)", tb.Code, tb.Cx, tb.Cy)
		}
	}
	if len(tables) != 56 || byCap[2] != 17 || byCap[4] != 23 || byCap[6] != 15 || byCap[8] != 1 {
		t.Fatalf("got %d tables, by capacity %v", len(tables), byCap)
	}
}

func TestSeedTablesIsIdempotent(t *testing.T) {
	d, err := db.Open(t.Context(), t.TempDir()+"/app.db")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}

	n, err := seed.Tables(t.Context(), d, strings.NewReader(seed.TablesCSV), false)
	if err != nil || n != 56 {
		t.Fatalf("first seed: n=%d err=%v", n, err)
	}

	// An edit made in the floor-plan editor must survive a re-seed.
	if _, err := d.W.Exec(`UPDATE restaurant_tables SET cx = 1 WHERE code = '24'`); err != nil {
		t.Fatal(err)
	}
	n, err = seed.Tables(t.Context(), d, strings.NewReader(seed.TablesCSV), false)
	if err != nil || n != 0 {
		t.Fatalf("second seed: n=%d err=%v", n, err)
	}
	var cx float64
	d.R.QueryRow(`SELECT cx FROM restaurant_tables WHERE code = '24'`).Scan(&cx)
	if cx != 1 {
		t.Fatalf("re-seed overwrote edited table: cx=%v", cx)
	}

	counts, err := store.New(d.R).CountTablesByCapacity(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(counts) != 4 || counts[0].N != 17 || counts[1].N != 23 || counts[2].N != 15 || counts[3].N != 1 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestParseTablesRejectsBadInput(t *testing.T) {
	head := "code,capacity,shape,cx,cy,width,height,rotation,group,reservable,note\n"
	bad := map[string]string{
		"wrong header":   "a,b\n1,2\n",
		"duplicate":      head + "1,2,rect,1,1,1,1,0,,1,\n1,2,rect,1,1,1,1,0,,1,\n",
		"zero cap":       head + "1,0,rect,1,1,1,1,0,,1,\n",
		"bad reservable": head + "1,2,rect,1,1,1,1,0,,x,\n",
		"bad number":     head + "1,2,rect,x,1,1,1,0,,1,\n",
	}
	for name, in := range bad {
		if _, err := seed.ParseTables(strings.NewReader(in)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestSeedReplaceKeepsTablesWithReservations(t *testing.T) {
	d, err := db.Open(t.Context(), t.TempDir()+"/app.db")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	old := "code,capacity,shape,cx,cy,width,height,rotation,group,reservable,note\n1,2,rect,1,1,1,1,0,,1,\n2,2,rect,2,2,1,1,0,,1,\n"
	if _, err := seed.Tables(t.Context(), d, strings.NewReader(old), false); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.Exec(`INSERT INTO events (id, name, event_date, created_at, updated_at) VALUES (1, 'E', '2027-01-01', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.Exec(`INSERT INTO users (id, name, email, password_hash, created_at, updated_at) VALUES (1, 'U', 'u@x', 'x', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.Exec(`INSERT INTO reservations (id, event_id, guest_name, guest_phone, phone_normalized, party_size, status, created_by, updated_by, created_at, updated_at)
		VALUES (1, 1, 'G', '1', '+901', 2, 'cancelled', 1, 1, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.Exec(`INSERT INTO reservation_tables (reservation_id, table_id, event_id, active) VALUES (1, (SELECT id FROM restaurant_tables WHERE code = '2'), 1, 0)`); err != nil {
		t.Fatal(err)
	}

	n, err := seed.Tables(t.Context(), d, strings.NewReader(seed.TablesCSV), true)
	if err != nil || n != 56 {
		t.Fatalf("replace: n=%d err=%v", n, err)
	}
	var total, kept, red int
	d.R.QueryRow(`SELECT COUNT(*) FROM restaurant_tables`).Scan(&total)
	d.R.QueryRow(`SELECT COUNT(*) FROM restaurant_tables WHERE code = 'eski-2' AND is_active = 0`).Scan(&kept)
	d.R.QueryRow(`SELECT COUNT(*) FROM restaurant_tables WHERE is_reservable = 0 AND is_active = 1`).Scan(&red)
	if total != 57 || kept != 1 || red != 0 {
		t.Fatalf("total=%d kept=%d notReservable=%d", total, kept, red)
	}
}

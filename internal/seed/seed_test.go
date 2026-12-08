package seed_test

import (
	"strings"
	"testing"

	"reservation/internal/db"
	"reservation/internal/db/store"
	"reservation/internal/seed"
)

// The sketch was counted by hand: 17×2 + 23×4 + 15×6 = 55 tables (docs/PLAN.md §4).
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
	if len(tables) != 55 || byCap[2] != 17 || byCap[4] != 23 || byCap[6] != 15 {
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

	n, err := seed.Tables(t.Context(), d, strings.NewReader(seed.TablesCSV))
	if err != nil || n != 55 {
		t.Fatalf("first seed: n=%d err=%v", n, err)
	}

	// An edit made in the floor-plan editor must survive a re-seed.
	if _, err := d.W.Exec(`UPDATE restaurant_tables SET cx = 1 WHERE code = '24'`); err != nil {
		t.Fatal(err)
	}
	n, err = seed.Tables(t.Context(), d, strings.NewReader(seed.TablesCSV))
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
	if len(counts) != 3 || counts[0].N != 17 || counts[1].N != 23 || counts[2].N != 15 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestParseTablesRejectsBadInput(t *testing.T) {
	head := "code,capacity,shape,cx,cy,width,height,rotation,group,note\n"
	bad := map[string]string{
		"wrong header": "a,b\n1,2\n",
		"duplicate":    head + "1,2,rect,1,1,1,1,0,,\n1,2,rect,1,1,1,1,0,,\n",
		"zero cap":     head + "1,0,rect,1,1,1,1,0,,\n",
		"bad number":   head + "1,2,rect,x,1,1,1,0,,\n",
	}
	for name, in := range bad {
		if _, err := seed.ParseTables(strings.NewReader(in)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

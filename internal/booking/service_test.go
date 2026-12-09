package booking_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"reservation/internal/auth"
	"reservation/internal/booking"
	"reservation/internal/db"
	"reservation/internal/seed"
)

type env struct {
	d    *db.DB
	path string
	svc  *booking.Service
	user int64
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	path := t.TempDir() + "/test.db"
	d, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if _, err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Tables(ctx, d, strings.NewReader(seed.TablesCSV), false); err != nil {
		t.Fatal(err)
	}
	u, err := auth.CreateUser(ctx, d, "Ayşe", "ayse@ornek.com", "dogru-sifre-1")
	if err != nil {
		t.Fatal(err)
	}
	return &env{d: d, path: path, svc: &booking.Service{DB: d}, user: u.ID}
}

func (e *env) tableID(t *testing.T, code string) int64 {
	t.Helper()
	var id int64
	if err := e.d.R.QueryRow(`SELECT id FROM restaurant_tables WHERE code = ?`, code).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) event(t *testing.T, name string) booking.Event {
	t.Helper()
	ev, err := e.svc.CreateEvent(context.Background(), booking.EventInput{Name: name, Date: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func in(party int64, tables ...int64) booking.Input {
	return booking.Input{GuestName: "Ahmet Yılmaz", GuestPhone: "0532 123 45 67", PartySize: party, TableIDs: tables}
}

func (e *env) book(t *testing.T, eventID int64, party int64, tables ...int64) booking.Reservation {
	t.Helper()
	r, err := e.svc.Create(context.Background(), e.user, eventID, in(party, tables...))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return r
}

func (e *env) activeRows(t *testing.T, eventID int64) int {
	t.Helper()
	var n int
	if err := e.d.R.QueryRow(`SELECT COUNT(*) FROM reservation_tables WHERE event_id = ? AND active = 1`, eventID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func fields(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *booking.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want *ValidationError, got %T %v", err, err)
	}
	return ve.Fields
}

func TestCreateEventValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for name, c := range map[string]struct {
		in    booking.EventInput
		field string
	}{
		"empty name":      {booking.EventInput{Name: "   ", Date: "2026-12-31"}, "name"},
		"too long name":   {booking.EventInput{Name: strings.Repeat("a", 81), Date: "2026-12-31"}, "name"},
		"empty date":      {booking.EventInput{Name: "Yılbaşı", Date: ""}, "date"},
		"bad date":        {booking.EventInput{Name: "Yılbaşı", Date: "31.12.2026"}, "date"},
		"impossible date": {booking.EventInput{Name: "Yılbaşı", Date: "2026-02-30"}, "date"},
	} {
		_, err := e.svc.CreateEvent(ctx, c.in)
		if f := fields(t, err); f[c.field] == "" {
			t.Errorf("%s: fields %v", name, f)
		}
	}
	ev, err := e.svc.CreateEvent(ctx, booking.EventInput{Name: "  Yılbaşı   Gecesi ", Date: "2026-12-31"})
	if err != nil || ev.ID == 0 || ev.Name != "Yılbaşı Gecesi" || ev.Date != "2026-12-31" {
		t.Fatalf("%+v %v", ev, err)
	}
}

func TestUpdateEvent(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	if err := e.svc.UpdateEvent(context.Background(), ev.ID, booking.EventInput{Name: "B", Date: "2027-01-02"}); err != nil {
		t.Fatal(err)
	}
	d, _ := e.svc.GetEvent(context.Background(), ev.ID)
	if d.Event.Name != "B" || d.Event.Date != "2027-01-02" {
		t.Fatalf("%+v", d.Event)
	}
	if err := e.svc.UpdateEvent(context.Background(), 999, booking.EventInput{Name: "B", Date: "2027-01-02"}); !errors.Is(err, booking.ErrEventNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateDefaultsToOption(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	r := e.book(t, ev.ID, 4, e.tableID(t, "30"))
	if r.Status != booking.StatusOption || r.EventID != ev.ID || r.PhoneNormalized != "+905321234567" ||
		len(r.Tables) != 1 || r.Tables[0].Code != "30" || r.TotalCapacity != 4 {
		t.Fatalf("%+v", r)
	}
	i := in(4, e.tableID(t, "31"))
	i.Status = booking.StatusConfirmed
	c, err := e.svc.Create(context.Background(), e.user, ev.ID, i)
	if err != nil || c.Status != booking.StatusConfirmed {
		t.Fatalf("%+v %v", c, err)
	}
	i = in(4, e.tableID(t, "32"))
	i.Status = booking.StatusCancelled
	_, err = e.svc.Create(context.Background(), e.user, ev.ID, i)
	if f := fields(t, err); f["status"] == "" {
		t.Fatalf("fields %v", f)
	}
}

func TestCreateValidationAndUnknownEvent(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	_, err := e.svc.Create(context.Background(), e.user, ev.ID, booking.Input{GuestPhone: "123", PartySize: 0})
	f := fields(t, err)
	for _, k := range []string{"guest_name", "guest_phone", "party_size", "table_ids"} {
		if f[k] == "" {
			t.Errorf("missing field error %s: %v", k, f)
		}
	}
	_, err = e.svc.Create(context.Background(), e.user, 999, in(2, e.tableID(t, "21")))
	if !errors.Is(err, booking.ErrEventNotFound) {
		t.Fatalf("got %v", err)
	}
	_, err = e.svc.Create(context.Background(), e.user, ev.ID, in(2, 99999))
	if f := fields(t, err); f["table_ids"] == "" {
		t.Fatalf("unknown table: %v", f)
	}
}

func TestSameTableSameEventConflicts(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	t24 := e.tableID(t, "30")
	e.book(t, ev.ID, 4, t24)
	_, err := e.svc.Create(context.Background(), e.user, ev.ID, in(2, t24))
	var ce *booking.ConflictError
	if !errors.As(err, &ce) || !slices.Equal(ce.TableCodes, []string{"30"}) || !slices.Equal(ce.TableIDs, []int64{t24}) {
		t.Fatalf("got %T %v", err, err)
	}
}

func TestSameTableDifferentEventOK(t *testing.T) {
	e := newEnv(t)
	a, b := e.event(t, "A"), e.event(t, "B")
	t24 := e.tableID(t, "30")
	e.book(t, a.ID, 4, t24)
	e.book(t, b.ID, 4, t24)
}

func TestCancelFreesTablesButKeepsThem(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := e.event(t, "A")
	t24 := e.tableID(t, "30")
	r := e.book(t, ev.ID, 4, t24)
	c, err := e.svc.ChangeStatus(ctx, e.user, r.ID, booking.StatusCancelled)
	if err != nil || c.Status != booking.StatusCancelled || len(c.Tables) != 1 || c.Tables[0].ID != t24 {
		t.Fatalf("%+v %v", c, err)
	}
	if n := e.activeRows(t, ev.ID); n != 0 {
		t.Fatalf("active rows after cancel: %d", n)
	}
	e.book(t, ev.ID, 4, t24) // table is free again
	got, err := e.svc.Get(ctx, r.ID)
	if err != nil || len(got.Tables) != 1 {
		t.Fatalf("cancelled lost its tables: %+v %v", got, err)
	}
}

func TestStatusTransitions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := e.event(t, "A")
	r := e.book(t, ev.ID, 4, e.tableID(t, "30"))
	for _, to := range []booking.Status{booking.StatusConfirmed, booking.StatusOption, booking.StatusConfirmed, booking.StatusCancelled} {
		got, err := e.svc.ChangeStatus(ctx, e.user, r.ID, to)
		if err != nil || got.Status != to {
			t.Fatalf("to %s: %+v %v", to, got, err)
		}
	}
	for _, to := range []booking.Status{booking.StatusOption, booking.StatusConfirmed, booking.StatusCancelled} {
		_, err := e.svc.ChangeStatus(ctx, e.user, r.ID, to)
		var te *booking.TransitionError
		if !errors.As(err, &te) || te.From != booking.StatusCancelled || te.To != to {
			t.Fatalf("cancelled -> %s: %T %v", to, err, err)
		}
	}
	if _, err := e.svc.ChangeStatus(ctx, e.user, r.ID, "bogus"); fields(t, err)["status"] == "" {
		t.Fatal("bogus status accepted")
	}
	if _, err := e.svc.ChangeStatus(ctx, e.user, 999, booking.StatusConfirmed); !errors.Is(err, booking.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestMultiTableConflictWritesNothing(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	t24, t25, t26 := e.tableID(t, "30"), e.tableID(t, "31"), e.tableID(t, "32")
	e.book(t, ev.ID, 4, t25)
	before := e.activeRows(t, ev.ID)
	_, err := e.svc.Create(context.Background(), e.user, ev.ID, in(10, t24, t25, t26))
	var ce *booking.ConflictError
	if !errors.As(err, &ce) || !slices.Equal(ce.TableCodes, []string{"31"}) {
		t.Fatalf("got %T %v", err, err)
	}
	var res, rows int
	e.d.R.QueryRow(`SELECT COUNT(*) FROM reservations`).Scan(&res)
	e.d.R.QueryRow(`SELECT COUNT(*) FROM reservation_tables`).Scan(&rows)
	if res != 1 || rows != 1 || e.activeRows(t, ev.ID) != before {
		t.Fatalf("partial write: reservations=%d rows=%d", res, rows)
	}
}

func TestCapacity(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	t16 := e.tableID(t, "21") // seats 2
	_, err := e.svc.Create(context.Background(), e.user, ev.ID, in(3, t16))
	var ce *booking.CapacityError
	if !errors.As(err, &ce) || ce.Capacity != 2 || ce.PartySize != 3 {
		t.Fatalf("got %T %v", err, err)
	}
	i := in(3, t16)
	i.CapacityOverrideReason = "  çocuk kucakta "
	r, err := e.svc.Create(context.Background(), e.user, ev.ID, i)
	if err != nil || r.CapacityOverrideReason != "çocuk kucakta" {
		t.Fatalf("%+v %v", r, err)
	}
	// A reason is dropped when the tables are big enough.
	i = in(2, e.tableID(t, "30"))
	i.CapacityOverrideReason = "gereksiz"
	r, err = e.svc.Create(context.Background(), e.user, ev.ID, i)
	if err != nil || r.CapacityOverrideReason != "" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestInactiveOrNonReservableTableRejected(t *testing.T) {
	e := newEnv(t)
	ev := e.event(t, "A")
	for col, code := range map[string]string{"is_active": "30", "is_reservable": "31"} {
		if _, err := e.d.W.Exec(`UPDATE restaurant_tables SET `+col+` = 0 WHERE code = ?`, code); err != nil {
			t.Fatal(err)
		}
		_, err := e.svc.Create(context.Background(), e.user, ev.ID, in(2, e.tableID(t, code)))
		if f := fields(t, err); f["table_ids"] == "" {
			t.Errorf("%s=0 accepted: %v", col, f)
		}
	}
}

func TestUpdateMovesTablesAndExcludesItself(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := e.event(t, "A")
	t24, t25, t26 := e.tableID(t, "30"), e.tableID(t, "31"), e.tableID(t, "32")
	r := e.book(t, ev.ID, 4, t24)
	other := e.book(t, ev.ID, 4, t26)

	// Same table, new name: must not conflict with itself.
	i := in(4, t24)
	i.GuestName = "Mehmet Demir"
	got, err := e.svc.Update(ctx, e.user, r.ID, i)
	if err != nil || got.GuestName != "Mehmet Demir" {
		t.Fatalf("%+v %v", got, err)
	}
	// Move to a free table; the old one frees up.
	got, err = e.svc.Update(ctx, e.user, r.ID, in(4, t25))
	if err != nil || len(got.Tables) != 1 || got.Tables[0].ID != t25 {
		t.Fatalf("%+v %v", got, err)
	}
	e.book(t, ev.ID, 4, t24)
	// Move onto another booking's table: conflict, unchanged.
	_, err = e.svc.Update(ctx, e.user, r.ID, in(4, t25, t26))
	var ce *booking.ConflictError
	if !errors.As(err, &ce) || !slices.Equal(ce.TableCodes, []string{"32"}) {
		t.Fatalf("got %T %v", err, err)
	}
	again, _ := e.svc.Get(ctx, r.ID)
	if len(again.Tables) != 1 || again.Tables[0].ID != t25 {
		t.Fatalf("changed after failed update: %+v", again.Tables)
	}
	if o, _ := e.svc.Get(ctx, other.ID); len(o.Tables) != 1 {
		t.Fatalf("other booking touched: %+v", o.Tables)
	}
	if _, err := e.svc.Update(ctx, e.user, 999, in(4, t25)); !errors.Is(err, booking.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateCancelledCannotMoveTables(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := e.event(t, "A")
	t24, t25 := e.tableID(t, "30"), e.tableID(t, "31")
	r := e.book(t, ev.ID, 4, t24)
	if _, err := e.svc.ChangeStatus(ctx, e.user, r.ID, booking.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	i := in(4, t24)
	i.GuestName = "Yeni Ad"
	got, err := e.svc.Update(ctx, e.user, r.ID, i)
	if err != nil || got.GuestName != "Yeni Ad" || got.Status != booking.StatusCancelled || len(got.Tables) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	if n := e.activeRows(t, ev.ID); n != 0 {
		t.Fatalf("cancelled update re-activated tables: %d", n)
	}
	_, err = e.svc.Update(ctx, e.user, r.ID, in(4, t25))
	if f := fields(t, err); f["table_ids"] == "" {
		t.Fatalf("fields %v", f)
	}
}

func TestGetEventCountsIgnoreCancelled(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := e.event(t, "A")
	t24, t25, t26, t27 := e.tableID(t, "30"), e.tableID(t, "31"), e.tableID(t, "32"), e.tableID(t, "33")
	a := e.book(t, ev.ID, 4, t24)
	b := e.book(t, ev.ID, 6, t25, t26)
	c := e.book(t, ev.ID, 3, t27)
	if _, err := e.svc.ChangeStatus(ctx, e.user, b.ID, booking.StatusConfirmed); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ChangeStatus(ctx, e.user, c.ID, booking.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	d, err := e.svc.GetEvent(ctx, ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Event.Bookings != 2 || d.Event.Confirmed != 1 || d.Event.Guests != 10 || d.Event.TablesTaken != 3 {
		t.Fatalf("%+v", d.Event)
	}
	if len(d.Reservations) != 3 {
		t.Fatalf("reservations include cancelled: want 3, got %d", len(d.Reservations))
	}
	want := map[int64]int64{t24: a.ID, t25: b.ID, t26: b.ID}
	if len(d.Occupancy) != len(want) {
		t.Fatalf("occupancy %v", d.Occupancy)
	}
	for k, v := range want {
		if d.Occupancy[k] != v {
			t.Fatalf("occupancy %v, want %v", d.Occupancy, want)
		}
	}
	// ListEvents reports the same numbers.
	list, err := e.svc.ListEvents(ctx)
	if err != nil || len(list) != 1 || list[0].Bookings != 2 || list[0].Confirmed != 1 || list[0].Guests != 10 || list[0].TablesTaken != 3 {
		t.Fatalf("%+v %v", list, err)
	}
	if _, err := e.svc.GetEvent(ctx, 999); !errors.Is(err, booking.ErrEventNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestDeleteEvent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	empty := e.event(t, "empty")
	if err := e.svc.DeleteEvent(ctx, empty.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GetEvent(ctx, empty.ID); !errors.Is(err, booking.ErrEventNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := e.svc.DeleteEvent(ctx, empty.ID); !errors.Is(err, booking.ErrEventNotFound) {
		t.Fatalf("delete twice: %v", err)
	}

	ev := e.event(t, "busy")
	r := e.book(t, ev.ID, 4, e.tableID(t, "30"))
	if err := e.svc.DeleteEvent(ctx, ev.ID); !errors.Is(err, booking.ErrEventNotEmpty) {
		t.Fatalf("with reservation: %v", err)
	}
	// Cancelled bookings still count.
	if _, err := e.svc.ChangeStatus(ctx, e.user, r.ID, booking.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DeleteEvent(ctx, ev.ID); !errors.Is(err, booking.ErrEventNotEmpty) {
		t.Fatalf("with cancelled reservation: %v", err)
	}
}

func TestNormalizePhone(t *testing.T) {
	valid := map[string]string{
		"0532 123 45 67":     "+905321234567",
		"+90 532 123 45 67":  "+905321234567",
		"0090 532 123 45 67": "+905321234567",
		"5321234567":         "+905321234567",
		"(532) 123-4567":     "+905321234567",
		"0212 555 00 11":     "+902125550011",
		"+49 151 2345 6789":  "+4915123456789",
	}
	for raw, want := range valid {
		if got, err := booking.NormalizePhone(raw); err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "123", "0532 123 45", "abc"} {
		if got, err := booking.NormalizePhone(raw); !errors.Is(err, booking.ErrBadPhone) {
			t.Errorf("NormalizePhone(%q) = %q, %v; want ErrBadPhone", raw, got, err)
		}
	}
}

func TestStatusMachine(t *testing.T) {
	const o, c, x = booking.StatusOption, booking.StatusConfirmed, booking.StatusCancelled
	all := []booking.Status{o, c, x, "", "bogus"}
	allowed := map[[2]booking.Status]bool{{o, c}: true, {o, x}: true, {c, o}: true, {c, x}: true}
	for _, from := range all {
		for _, to := range all {
			if got := booking.CanTransition(from, to); got != allowed[[2]booking.Status{from, to}] {
				t.Errorf("CanTransition(%q, %q) = %v", from, to, got)
			}
		}
	}
	for s, want := range map[booking.Status][2]bool{o: {true, true}, c: {true, true}, x: {true, false}, "": {false, false}, "bogus": {false, false}} {
		if s.Valid() != want[0] || s.Active() != want[1] {
			t.Errorf("%q: Valid=%v Active=%v", s, s.Valid(), s.Active())
		}
	}
}

// The critical guarantee: many writers racing for one table of one event, through two
// separate database handles on the same file, yield exactly one booking.
func TestConcurrentSameTableOneWinner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	d2, err := db.Open(ctx, e.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d2.Close() })
	svcs := []*booking.Service{e.svc, {DB: d2}}

	ev := e.event(t, "A")
	t24 := e.tableID(t, "30")

	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = svcs[i%2].Create(ctx, e.user, ev.ID, in(4, t24))
		}()
	}
	close(start)
	wg.Wait()

	ok, conflicts := 0, 0
	for _, err := range errs {
		var ce *booking.ConflictError
		switch {
		case err == nil:
			ok++
		case errors.As(err, &ce):
			conflicts++
		default:
			t.Errorf("unexpected error %T: %v", err, err)
		}
	}
	if ok != 1 || conflicts != n-1 {
		t.Fatalf("successes=%d conflicts=%d", ok, conflicts)
	}
	var rows int
	if err := e.d.R.QueryRow(`SELECT COUNT(*) FROM reservation_tables WHERE event_id = ? AND table_id = ? AND active = 1`, ev.ID, t24).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("active reservation_tables rows = %d", rows)
	}
	var res int
	e.d.R.QueryRow(`SELECT COUNT(*) FROM reservations WHERE event_id = ?`, ev.ID).Scan(&res)
	if res != 1 {
		t.Fatalf("reservations = %d", res)
	}
}

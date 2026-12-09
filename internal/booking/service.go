package booking

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"reservation/internal/auth"
	"reservation/internal/db"
	"reservation/internal/db/store"
)

const (
	MaxPartySize  = 100
	maxNameLen    = 100
	maxEventName  = 80
	maxPublicNote = 1000
	maxInternal   = 2000
	maxReasonLen  = 500
	maxTables     = 10
	DateLayout    = "2006-01-02"
)

type Service struct {
	DB  *db.DB
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// ---------------------------------------------------------------- events

type EventInput struct {
	Name string `json:"name"`
	Date string `json:"date"` // YYYY-MM-DD
}

type Event struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Date        string `json:"date"`
	Bookings    int64  `json:"bookings"`     // active (option + confirmed)
	Confirmed   int64  `json:"confirmed"`    // of which confirmed
	Guests      int64  `json:"guests"`       // people in active bookings
	TablesTaken int64  `json:"tables_taken"` // tables held by active bookings
	// PublicToken is the code in the customer-facing salon link (/salon/CODE). Staff only;
	// set on a single event (detail, create), left out of the list.
	PublicToken string `json:"public_token,omitempty"`
}

func validateEvent(in EventInput) (EventInput, error) {
	fe := fieldErrors{}
	in.Name = strings.Join(strings.Fields(in.Name), " ")
	if l := utf8.RuneCountInString(in.Name); l == 0 || l > maxEventName {
		fe.add("name", "Organizasyon adı 1–80 karakter olmalı.")
	}
	if _, err := time.Parse(DateLayout, in.Date); err != nil {
		fe.add("date", "Tarih seçin.")
	}
	return in, fe.err()
}

func (s *Service) ListEvents(ctx context.Context) ([]Event, error) {
	rows, err := store.New(s.DB.R).ListEventsWithStats(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, r := range rows {
		out[i] = Event{ID: r.ID, Name: r.Name, Date: r.EventDate, Bookings: r.Bookings, Confirmed: r.Confirmed, Guests: r.Guests, TablesTaken: r.TablesTaken}
	}
	return out, nil
}

func (s *Service) CreateEvent(ctx context.Context, in EventInput) (Event, error) {
	in, err := validateEvent(in)
	if err != nil {
		return Event{}, err
	}
	var e store.Event
	token, _ := auth.NewToken()
	err = s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		now := s.now().Unix()
		e, err = store.New(tx).InsertEvent(ctx, store.InsertEventParams{Name: in.Name, EventDate: in.Date, PublicToken: token, CreatedAt: now, UpdatedAt: now})
		return err
	})
	return Event{ID: e.ID, Name: e.Name, Date: e.EventDate, PublicToken: e.PublicToken}, err
}

func (s *Service) UpdateEvent(ctx context.Context, id int64, in EventInput) error {
	in, err := validateEvent(in)
	if err != nil {
		return err
	}
	return s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		n, err := store.New(tx).UpdateEvent(ctx, store.UpdateEventParams{Name: in.Name, EventDate: in.Date, UpdatedAt: s.now().Unix(), ID: id})
		if err == nil && n == 0 {
			return ErrEventNotFound
		}
		return err
	})
}

// DeleteEvent removes an event that has no bookings at all (cancelled ones included,
// so no guest record is ever deleted by accident).
func (s *Service) DeleteEvent(ctx context.Context, id int64) error {
	return s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		if _, err := q.GetEvent(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return ErrEventNotFound
		} else if err != nil {
			return err
		}
		n, err := q.CountEventReservations(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrEventNotEmpty
		}
		_, err = q.DeleteEvent(ctx, id)
		return err
	})
}

// EventDetail is everything the event screen needs in one response.
type EventDetail struct {
	Event        Event         `json:"event"`
	Reservations []Reservation `json:"reservations"` // all, cancelled included
	// Occupancy maps table id → the active reservation holding it.
	Occupancy map[int64]int64 `json:"occupancy"`
}

func (s *Service) GetEvent(ctx context.Context, id int64) (EventDetail, error) {
	q := store.New(s.DB.R)
	e, err := q.GetEvent(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return EventDetail{}, ErrEventNotFound
	} else if err != nil {
		return EventDetail{}, err
	}
	rows, err := q.ListEventReservations(ctx, id)
	if err != nil {
		return EventDetail{}, err
	}
	list, err := attachTables(ctx, q, rows)
	if err != nil {
		return EventDetail{}, err
	}
	occ, err := q.EventOccupancy(ctx, id)
	if err != nil {
		return EventDetail{}, err
	}
	d := EventDetail{Event: Event{ID: e.ID, Name: e.Name, Date: e.EventDate, PublicToken: e.PublicToken}, Reservations: list, Occupancy: map[int64]int64{}}
	for _, o := range occ {
		d.Occupancy[o.TableID] = o.ReservationID
	}
	for _, r := range list {
		if r.Status.Active() {
			d.Event.Bookings++
			d.Event.Guests += r.PartySize
			if r.Status == StatusConfirmed {
				d.Event.Confirmed++
			}
		}
	}
	d.Event.TablesTaken = int64(len(d.Occupancy))
	return d, nil
}

// ---------------------------------------------------------------- reservations

// Input is the booking form.
type Input struct {
	GuestName              string  `json:"guest_name"`
	GuestPhone             string  `json:"guest_phone"`
	PartySize              int64   `json:"party_size"`
	TableIDs               []int64 `json:"table_ids"`
	Status                 Status  `json:"status"` // create only: option (default) or confirmed
	PublicNote             string  `json:"public_note"`
	InternalNote           string  `json:"internal_note"`
	CapacityOverrideReason string  `json:"capacity_override_reason"`
}

type TableRef struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	Capacity int64  `json:"capacity"`
}

// Reservation is the staff-facing representation (never used by public endpoints).
type Reservation struct {
	ID                     int64      `json:"id"`
	EventID                int64      `json:"event_id"`
	GuestName              string     `json:"guest_name"`
	GuestPhone             string     `json:"guest_phone"`
	PhoneNormalized        string     `json:"phone_normalized"`
	PartySize              int64      `json:"party_size"`
	Status                 Status     `json:"status"`
	PublicNote             string     `json:"public_note"`
	InternalNote           string     `json:"internal_note"`
	CapacityOverrideReason string     `json:"capacity_override_reason"`
	Tables                 []TableRef `json:"tables"`
	TotalCapacity          int64      `json:"total_capacity"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type normalized struct {
	in       Input
	phone    string
	tableIDs []int64
}

func validate(in Input, creating bool) (normalized, error) {
	fe := fieldErrors{}
	n := normalized{in: in}

	n.in.GuestName = strings.Join(strings.Fields(in.GuestName), " ")
	switch l := utf8.RuneCountInString(n.in.GuestName); {
	case l == 0:
		fe.add("guest_name", "Ad zorunlu.")
	case l > maxNameLen:
		fe.add("guest_name", "Ad en fazla 100 karakter olabilir.")
	}

	n.in.GuestPhone = strings.TrimSpace(in.GuestPhone)
	if n.in.GuestPhone == "" {
		fe.add("guest_phone", "Telefon zorunlu.")
	} else if p, err := NormalizePhone(n.in.GuestPhone); err != nil {
		fe.add("guest_phone", "Telefon numarası geçersiz.")
	} else {
		n.phone = p
	}

	if in.PartySize < 1 || in.PartySize > MaxPartySize {
		fe.add("party_size", "Kişi sayısı 1–100 arasında olmalı.")
	}

	ids := slices.Clone(in.TableIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	switch {
	case len(ids) == 0:
		fe.add("table_ids", "En az bir masa seçin.")
	case len(ids) > maxTables:
		fe.add("table_ids", "En fazla 10 masa seçilebilir.")
	}
	n.tableIDs = ids

	if creating {
		if n.in.Status == "" {
			n.in.Status = StatusOption
		}
		if !n.in.Status.Active() {
			fe.add("status", "Yeni kayıt 'option' ya da 'confirmed' olabilir.")
		}
	}

	n.in.PublicNote = strings.TrimSpace(in.PublicNote)
	n.in.InternalNote = strings.TrimSpace(in.InternalNote)
	n.in.CapacityOverrideReason = strings.TrimSpace(in.CapacityOverrideReason)
	if utf8.RuneCountInString(n.in.PublicNote) > maxPublicNote {
		fe.add("public_note", "Not en fazla 1000 karakter olabilir.")
	}
	if utf8.RuneCountInString(n.in.InternalNote) > maxInternal {
		fe.add("internal_note", "Ekip notu en fazla 2000 karakter olabilir.")
	}
	if utf8.RuneCountInString(n.in.CapacityOverrideReason) > maxReasonLen {
		fe.add("capacity_override_reason", "Açıklama en fazla 500 karakter olabilir.")
	}
	return n, fe.err()
}

// checkTables runs inside the write transaction: the tables exist and may be booked,
// the capacity rule holds, and no other active booking of this event holds them.
// The partial unique index on reservation_tables enforces the last rule as well; this
// check exists to report it as a friendly 409 instead of a constraint error.
func checkTables(ctx context.Context, q *store.Queries, eventID int64, n *normalized, excludeID int64, keep []int64) error {
	tables, err := q.GetTablesByIDs(ctx, n.tableIDs)
	if err != nil {
		return err
	}
	if len(tables) != len(n.tableIDs) {
		return &ValidationError{Fields: map[string]string{"table_ids": "Seçilen masalardan biri bulunamadı."}}
	}
	var capacity int64
	codeOf := map[int64]string{}
	for _, t := range tables {
		capacity += t.Capacity
		codeOf[t.ID] = t.Code
		// A table already on this booking may stay even if it was since closed.
		if (t.IsActive != 1 || t.IsReservable != 1) && !slices.Contains(keep, t.ID) {
			return &ValidationError{Fields: map[string]string{"table_ids": "Masa " + t.Code + " rezervasyona kapalı."}}
		}
	}
	if capacity < n.in.PartySize && n.in.CapacityOverrideReason == "" {
		return &CapacityError{Capacity: capacity, PartySize: n.in.PartySize}
	}
	if capacity >= n.in.PartySize {
		n.in.CapacityOverrideReason = ""
	}

	taken, err := q.TakenTables(ctx, store.TakenTablesParams{EventID: eventID, ExcludeID: excludeID, TableIds: n.tableIDs})
	if err != nil {
		return err
	}
	if len(taken) > 0 {
		ce := &ConflictError{}
		for _, id := range taken {
			ce.TableIDs = append(ce.TableIDs, id)
			ce.TableCodes = append(ce.TableCodes, codeOf[id])
		}
		return ce
	}
	return nil
}

// isTableUniqueViolation recognises the partial unique index firing (two writers that
// somehow both passed checkTables). Reported as a conflict, never as a 500.
func isTableUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: reservation_tables")
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (s *Service) Create(ctx context.Context, userID, eventID int64, in Input) (Reservation, error) {
	n, err := validate(in, true)
	if err != nil {
		return Reservation{}, err
	}
	var out Reservation
	err = s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		if _, err := q.GetEvent(ctx, eventID); errors.Is(err, sql.ErrNoRows) {
			return ErrEventNotFound
		} else if err != nil {
			return err
		}
		if err := checkTables(ctx, q, eventID, &n, 0, nil); err != nil {
			return err
		}
		now := s.now().Unix()
		id, err := q.InsertReservation(ctx, store.InsertReservationParams{
			EventID: eventID, GuestName: n.in.GuestName, GuestPhone: n.in.GuestPhone, PhoneNormalized: n.phone,
			PartySize: n.in.PartySize, Status: string(n.in.Status),
			PublicNote: n.in.PublicNote, InternalNote: n.in.InternalNote, CapacityOverrideReason: n.in.CapacityOverrideReason,
			CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return err
		}
		for _, tid := range n.tableIDs {
			if err := q.InsertReservationTable(ctx, store.InsertReservationTableParams{ReservationID: id, TableID: tid, EventID: eventID, Active: 1}); err != nil {
				return err
			}
		}
		out, err = load(ctx, q, id)
		return err
	})
	if isTableUniqueViolation(err) {
		return Reservation{}, &ConflictError{}
	}
	return out, err
}

// Update replaces the editable fields (the client sends the whole form). The status is
// changed only through ChangeStatus.
func (s *Service) Update(ctx context.Context, userID, id int64, in Input) (Reservation, error) {
	n, err := validate(in, false)
	if err != nil {
		return Reservation{}, err
	}
	var out Reservation
	err = s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		cur, err := q.GetReservation(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		active := Status(cur.Status).Active()
		curTables, err := q.ListTablesForReservations(ctx, []int64{id})
		if err != nil {
			return err
		}
		keep := make([]int64, len(curTables))
		for i, t := range curTables {
			keep[i] = t.ID
		}
		slices.Sort(keep)

		if active {
			if err := checkTables(ctx, q, cur.EventID, &n, id, keep); err != nil {
				return err
			}
		} else if !slices.Equal(keep, n.tableIDs) {
			// A cancelled booking holds no tables; moving it makes no sense.
			return &ValidationError{Fields: map[string]string{"table_ids": "İptal edilmiş kaydın masası değiştirilemez."}}
		}

		if err := q.UpdateReservation(ctx, store.UpdateReservationParams{
			GuestName: n.in.GuestName, GuestPhone: n.in.GuestPhone, PhoneNormalized: n.phone, PartySize: n.in.PartySize,
			PublicNote: n.in.PublicNote, InternalNote: n.in.InternalNote, CapacityOverrideReason: n.in.CapacityOverrideReason,
			UpdatedBy: userID, UpdatedAt: s.now().Unix(), ID: id,
		}); err != nil {
			return err
		}
		if !slices.Equal(keep, n.tableIDs) {
			if err := q.DeleteReservationTables(ctx, id); err != nil {
				return err
			}
			for _, tid := range n.tableIDs {
				if err := q.InsertReservationTable(ctx, store.InsertReservationTableParams{ReservationID: id, TableID: tid, EventID: cur.EventID, Active: b2i(active)}); err != nil {
					return err
				}
			}
		}
		out, err = load(ctx, q, id)
		return err
	})
	if isTableUniqueViolation(err) {
		return Reservation{}, &ConflictError{}
	}
	return out, err
}

// ChangeStatus: option ⇄ confirmed, either → cancelled. Cancelling frees the tables.
func (s *Service) ChangeStatus(ctx context.Context, userID, id int64, to Status) (Reservation, error) {
	if !to.Valid() {
		return Reservation{}, &ValidationError{Fields: map[string]string{"status": "Geçersiz durum."}}
	}
	var out Reservation
	err := s.DB.WriteTx(ctx, func(tx *sql.Tx) error {
		q := store.New(tx)
		cur, err := q.GetReservation(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		from := Status(cur.Status)
		if !CanTransition(from, to) {
			return &TransitionError{From: from, To: to}
		}
		if err := q.SetReservationStatus(ctx, store.SetReservationStatusParams{Status: string(to), UpdatedBy: userID, UpdatedAt: s.now().Unix(), ID: id}); err != nil {
			return err
		}
		if !to.Active() {
			if err := q.DeactivateReservationTables(ctx, id); err != nil {
				return err
			}
		}
		out, err = load(ctx, q, id)
		return err
	})
	return out, err
}

func (s *Service) Get(ctx context.Context, id int64) (Reservation, error) {
	return load(ctx, store.New(s.DB.R), id)
}

func load(ctx context.Context, q *store.Queries, id int64) (Reservation, error) {
	r, err := q.GetReservation(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Reservation{}, ErrNotFound
	} else if err != nil {
		return Reservation{}, err
	}
	list, err := attachTables(ctx, q, []store.Reservation{r})
	if err != nil {
		return Reservation{}, err
	}
	return list[0], nil
}

func attachTables(ctx context.Context, q *store.Queries, rows []store.Reservation) ([]Reservation, error) {
	out := make([]Reservation, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]int64, len(rows))
	idx := map[int64]int{}
	for i, r := range rows {
		ids[i] = r.ID
		idx[r.ID] = i
		out[i] = Reservation{
			ID: r.ID, EventID: r.EventID, GuestName: r.GuestName, GuestPhone: r.GuestPhone, PhoneNormalized: r.PhoneNormalized,
			PartySize: r.PartySize, Status: Status(r.Status), PublicNote: r.PublicNote, InternalNote: r.InternalNote,
			CapacityOverrideReason: r.CapacityOverrideReason, Tables: []TableRef{},
			CreatedAt: time.Unix(r.CreatedAt, 0), UpdatedAt: time.Unix(r.UpdatedAt, 0),
		}
	}
	tables, err := q.ListTablesForReservations(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, t := range tables {
		r := &out[idx[t.ReservationID]]
		r.Tables = append(r.Tables, TableRef{ID: t.ID, Code: t.Code, Capacity: t.Capacity})
		r.TotalCapacity += t.Capacity
	}
	return out, nil
}

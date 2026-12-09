package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"reservation/internal/booking"
	"reservation/internal/config"
)

// cmdHold books the given tables for an event under one name each ("Rezerve"), e.g. the
// tables the restaurant keeps for itself. The bookings are ordinary, editable
// reservations. A table marked non-reservable is made reservable first.
func cmdHold(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("hold", flag.ContinueOnError)
	event := fs.Int64("event", 0, "organizasyon ID")
	tables := fs.String("tables", "", "masa kodları, virgülle: 11,40,43")
	name := fs.String("name", "Rezerve", "kayıt adı")
	email := fs.String("user", "", "kaydı açan kullanıcının e-postası")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *event == 0 || *tables == "" || *email == "" {
		return errors.New("kullanım: app hold --event ID --tables 11,40 --user e-posta [--name Rezerve]")
	}

	d, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()

	var uid int64
	if err := d.R.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, *email).Scan(&uid); err != nil {
		return fmt.Errorf("kullanıcı bulunamadı: %w", err)
	}
	svc := &booking.Service{DB: d}
	for _, code := range strings.Split(*tables, ",") {
		code = strings.TrimSpace(code)
		var id, capacity int64
		if err := d.R.QueryRowContext(ctx, `SELECT id, capacity FROM restaurant_tables WHERE code = ?`, code).Scan(&id, &capacity); err != nil {
			return fmt.Errorf("masa %s: %w", code, err)
		}
		if _, err := d.W.ExecContext(ctx, `UPDATE restaurant_tables SET is_reservable = 1, note = '' WHERE id = ?`, id); err != nil {
			return err
		}
		r, err := svc.Create(ctx, uid, *event, booking.Input{
			GuestName: *name, GuestPhone: "0000 000 00 00", PartySize: capacity,
			TableIDs: []int64{id}, Status: booking.StatusConfirmed,
			InternalNote: "Restoran tarafından ayrıldı",
		})
		if err != nil {
			return fmt.Errorf("masa %s: %w", code, err)
		}
		fmt.Printf("masa %s → kayıt %d (%s)\n", code, r.ID, *name)
	}
	return nil
}

// Package db owns the SQLite connections.
//
// SQLite allows exactly one writer at a time. We embrace that instead of fighting it:
//   - W: a single-connection pool whose transactions start with BEGIN IMMEDIATE, so a
//     transaction holds the write lock from its first statement. Any "check for conflicts,
//     then insert" logic run inside WriteTx is therefore race-free.
//   - R: a small read-only pool for everything else (WAL lets readers run alongside the writer).
package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type DB struct {
	R *sql.DB // read-only pool
	W *sql.DB // single writer
}

// Pragmas applied to every connection. journal_mode=WAL is persistent in the file;
// the others are per-connection and must be set on each one.
var commonPragmas = []string{
	"busy_timeout(5000)",
	"foreign_keys(1)",
	"synchronous(FULL)",
}

func dsn(path string, extra url.Values, pragmas ...string) string {
	q := url.Values{}
	for _, p := range append(pragmas, commonPragmas...) {
		q.Add("_pragma", p)
	}
	for k, vs := range extra {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	return "file:" + path + "?" + q.Encode()
}

// Open opens (creating if needed) the database file at path and verifies the pragmas.
func Open(ctx context.Context, path string) (*DB, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("db dizini: %w", err)
		}
	}

	w, err := sql.Open("sqlite", dsn(path, url.Values{"_txlock": {"immediate"}}, "journal_mode(WAL)"))
	if err != nil {
		return nil, err
	}
	w.SetMaxOpenConns(1)
	w.SetMaxIdleConns(1)
	w.SetConnMaxLifetime(0)
	w.SetConnMaxIdleTime(0)
	if err := w.PingContext(ctx); err != nil {
		w.Close()
		return nil, fmt.Errorf("db açılamadı %s: %w", path, err)
	}

	r, err := sql.Open("sqlite", dsn(path, nil, "query_only(1)"))
	if err != nil {
		w.Close()
		return nil, err
	}
	r.SetMaxOpenConns(4)

	d := &DB{R: r, W: w}
	if err := d.verify(ctx); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() error {
	errR := d.R.Close()
	errW := d.W.Close()
	if errW != nil {
		return errW
	}
	return errR
}

// verify fails loudly if the driver silently ignored a pragma we rely on.
func (d *DB) verify(ctx context.Context) error {
	checks := []struct {
		db    *sql.DB
		name  string
		query string
		want  string
	}{
		{d.W, "W journal_mode", "PRAGMA journal_mode", "wal"},
		{d.W, "W foreign_keys", "PRAGMA foreign_keys", "1"},
		{d.W, "W busy_timeout", "PRAGMA busy_timeout", "5000"},
		{d.W, "W synchronous", "PRAGMA synchronous", "2"}, // 2 = FULL
		{d.R, "R foreign_keys", "PRAGMA foreign_keys", "1"},
		{d.R, "R query_only", "PRAGMA query_only", "1"},
	}
	for _, c := range checks {
		var got string
		if err := c.db.QueryRowContext(ctx, c.query).Scan(&got); err != nil {
			return fmt.Errorf("pragma kontrolü %s: %w", c.name, err)
		}
		if got != c.want {
			return fmt.Errorf("pragma %s = %q, beklenen %q", c.name, got, c.want)
		}
	}
	return nil
}

// WriteTx runs fn inside a BEGIN IMMEDIATE transaction on the single writer connection.
// fn's error (or a panic) rolls back; otherwise the transaction commits.
func (d *DB) WriteTx(ctx context.Context, fn func(tx *sql.Tx) error) (err error) {
	tx, err := d.W.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

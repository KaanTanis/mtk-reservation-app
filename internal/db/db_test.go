package db_test

import (
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"reservation/internal/db"
)

func open(t *testing.T) (*db.DB, string) {
	t.Helper()
	path := t.TempDir() + "/app.db"
	d, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d, path
}

func TestMigrateFreshAndIdempotent(t *testing.T) {
	d, path := open(t)

	applied, err := d.Migrate(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) == 0 || applied[0] != "0001_init.sql" {
		t.Fatalf("applied = %v", applied)
	}

	again, err := d.Migrate(t.Context())
	if err != nil || len(again) != 0 {
		t.Fatalf("second run: applied=%v err=%v", again, err)
	}

	// Reopening an existing file must also be a no-op.
	d.Close()
	d2, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	if again, err := d2.Migrate(t.Context()); err != nil || len(again) != 0 {
		t.Fatalf("after reopen: applied=%v err=%v", again, err)
	}

	var n int
	if err := d2.R.QueryRow(`SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Fatalf("tables = %d, want 7", n)
	}
}

func TestReadPoolIsReadOnly(t *testing.T) {
	d, _ := open(t)
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.R.Exec(`INSERT INTO users (name,email,password_hash,created_at,updated_at) VALUES ('a','a@b.c','x',0,0)`); err == nil {
		t.Fatal("write through read pool succeeded")
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	d, _ := open(t)
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, err := d.W.Exec(`INSERT INTO sessions (token_hash,user_id,expires_at,created_at) VALUES ('h', 999, 0, 0)`)
	if err == nil {
		t.Fatal("FK violation was accepted")
	}
}

func TestWriteTxRollsBackOnError(t *testing.T) {
	d, _ := open(t)
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err := d.WriteTx(t.Context(), func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO users (name,email,password_hash,created_at,updated_at) VALUES ('a','a@b.c','x',0,0)`); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	var n int
	d.R.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n != 0 {
		t.Fatalf("rollback failed, users = %d", n)
	}
}

// The property F3 relies on: concurrent check-then-insert inside WriteTx never races.
// 50 goroutines each read a counter and write counter+1; with a real lock the result is exactly 50.
func TestWriteTxSerializesCheckThenAct(t *testing.T) {
	d, _ := open(t)
	if _, err := d.W.Exec(`CREATE TABLE counter (n INTEGER NOT NULL); INSERT INTO counter VALUES (0);`); err != nil {
		t.Fatal(err)
	}

	const workers = 50
	var wg sync.WaitGroup
	var failed atomic.Int32
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := d.WriteTx(t.Context(), func(tx *sql.Tx) error {
				var n int
				if err := tx.QueryRow(`SELECT n FROM counter`).Scan(&n); err != nil {
					return err
				}
				_, err := tx.Exec(`UPDATE counter SET n = ?`, n+1)
				return err
			})
			if err != nil {
				failed.Add(1)
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	var n int
	if err := d.R.QueryRow(`SELECT n FROM counter`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != workers || failed.Load() != 0 {
		t.Fatalf("counter = %d (failed %d), want %d", n, failed.Load(), workers)
	}
}

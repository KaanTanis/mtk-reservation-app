package db_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reservation/internal/db"
)

func seeded(t *testing.T) (*db.DB, string) {
	t.Helper()
	d, path := open(t)
	if _, err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.Exec(`INSERT INTO users (name,email,password_hash,created_at,updated_at) VALUES ('a','a@b.co','x',0,0)`); err != nil {
		t.Fatal(err)
	}
	return d, path
}

// The server keeps running (and holds un-checkpointed WAL data) while a backup is taken.
func TestBackupWhileOpenIncludesLatestData(t *testing.T) {
	_, path := seeded(t)
	dst := filepath.Join(t.TempDir(), "yedek.db")
	if err := db.Backup(t.Context(), path, dst); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dst)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("stat: %v %v", info.Mode(), err)
	}
	restored, err := db.Open(t.Context(), dst)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var n int
	if err := restored.R.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("users in backup = %d, %v", n, err)
	}
	if _, err := os.Stat(dst + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
}

func TestBackupRefusesBadSource(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "yok.db")
	dst := filepath.Join(dir, "yedek.db")
	if err := db.Backup(t.Context(), missing, dst); err == nil {
		t.Fatal("backup of a missing database succeeded")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("backup created the missing source")
	}

	empty := filepath.Join(dir, "bos.db")
	os.WriteFile(empty, nil, 0o600)
	if err := db.Backup(t.Context(), empty, dst); err == nil || !strings.Contains(err.Error(), "şema") {
		t.Fatalf("empty database: %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("failed backup left a file with the final name")
	}
}

func TestBackupOntoItselfRefused(t *testing.T) {
	_, path := seeded(t)
	if err := db.Backup(t.Context(), path, path); err == nil {
		t.Fatal("backup over the live database succeeded")
	}
}

func TestBackupDirRotation(t *testing.T) {
	_, path := seeded(t)
	dir := t.TempDir()
	foreign := filepath.Join(dir, "rez-onemli-not.db") // not our naming: must survive
	os.WriteFile(foreign, []byte("x"), 0o600)

	start := time.Date(2026, 12, 1, 4, 0, 0, 0, time.UTC)
	var removedTotal int
	for day := range 5 {
		_, removed, err := db.BackupDir(t.Context(), path, dir, 3, start.AddDate(0, 0, day))
		if err != nil {
			t.Fatal(err)
		}
		removedTotal += len(removed)
	}
	got, _ := filepath.Glob(filepath.Join(dir, "rez-2026*.db"))
	if len(got) != 3 || removedTotal != 2 || filepath.Base(got[0]) != "rez-20261203-040000.db" {
		t.Fatalf("kept %v, removed %d", got, removedTotal)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatal("rotation removed a file it did not create")
	}
}

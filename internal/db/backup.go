package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	backupPrefix = "rez-"
	backupSuffix = ".db"
	backupStamp  = "20060102-150405"
)

// Backup writes a consistent snapshot of the database at src to dst using VACUUM INTO,
// which is safe while the server is running (WAL contents are included).
//
// It deliberately does not use Open: it must never create a missing database (a wrong
// path would otherwise produce a valid-looking empty backup) and never migrate (the
// deploy script takes a backup *before* the new schema is applied).
func Backup(ctx context.Context, src, dst string) error {
	if _, err := os.Stat(src); err != nil {
		return fmt.Errorf("yedeklenecek veritabanı bulunamadı: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	if same, err := sameFile(src, dst); err != nil {
		return err
	} else if same {
		return errors.New("yedek dosyası veritabanının kendisi olamaz")
	}

	// Write next to the target and rename, so a half-written file never has the final name.
	tmp := dst + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	defer os.Remove(tmp) // no-op after a successful rename

	conn, err := sql.Open("sqlite", "file:"+src+"?mode=rw&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return fmt.Errorf("yedek alınamadı: %w", err)
	}
	if err := os.Chmod(tmp, 0o600); err != nil { // contains guest names and phones
		return err
	}
	if err := Verify(ctx, tmp); err != nil {
		return fmt.Errorf("yedek doğrulanamadı: %w", err)
	}
	return os.Rename(tmp, dst)
}

// Verify checks that path is an intact database of this application.
func Verify(ctx context.Context, path string) error {
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return err
	}
	defer conn.Close()

	var result string
	if err := conn.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("integrity_check: %s", result)
	}
	var version int
	if err := conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 0 {
		return errors.New("bu bir rezervasyon veritabanı değil (şema yok)")
	}
	return nil
}

// BackupDir writes a timestamped backup into dir and then keeps only the newest `keep`
// backups there (keep <= 0 keeps everything). Only files this function named are pruned.
// Returns the new file and the removed ones.
func BackupDir(ctx context.Context, src, dir string, keep int, now time.Time) (string, []string, error) {
	dst := filepath.Join(dir, backupPrefix+now.Format(backupStamp)+backupSuffix)
	if err := Backup(ctx, src, dst); err != nil {
		return "", nil, err
	}
	if keep <= 0 {
		return dst, nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return dst, nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && isBackupName(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // the timestamp sorts chronologically
	var removed []string
	for _, n := range names[:max(0, len(names)-keep)] {
		p := filepath.Join(dir, n)
		if err := os.Remove(p); err != nil {
			return dst, removed, err
		}
		removed = append(removed, p)
	}
	return dst, removed, nil
}

func isBackupName(n string) bool {
	stamp, ok := strings.CutPrefix(n, backupPrefix)
	if !ok {
		return false
	}
	stamp, ok = strings.CutSuffix(stamp, backupSuffix)
	if !ok {
		return false
	}
	_, err := time.Parse(backupStamp, stamp)
	return err == nil
}

func sameFile(a, b string) (bool, error) {
	ai, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	bi, err := os.Stat(b)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return os.SameFile(ai, bi), nil
}

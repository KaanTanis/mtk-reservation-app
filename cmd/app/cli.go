package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"reservation/internal/auth"
	"reservation/internal/config"
	"reservation/internal/db"
	"reservation/internal/db/store"
	"reservation/internal/seed"
)

// openDB opens the database and applies pending migrations, so every command
// (including serve) always runs against the current schema.
func openDB(ctx context.Context, cfg *config.Config) (*db.DB, error) {
	d, err := db.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	applied, err := d.Migrate(ctx)
	if err != nil {
		d.Close()
		return nil, err
	}
	for _, name := range applied {
		fmt.Fprintln(os.Stderr, "migration uygulandı:", name)
	}
	return d, nil
}

func cmdMigrate(ctx context.Context, cfg *config.Config) error {
	d, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()
	fmt.Println("veritabanı güncel:", cfg.DBPath)
	return nil
}

func cmdSeed(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("seed tables", flag.ContinueOnError)
	file := fs.String("file", "", "gömülü masalar.csv yerine bu dosyayı kullan")
	replace := fs.Bool("replace", false, "var olan tüm masaları silip CSV'yi yükle (kayıt geçmişi olan masalar pasif kalır)")
	if len(args) == 0 || args[0] != "tables" {
		return errors.New("kullanım: app seed tables [--file masalar.csv] [--replace]")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	var r io.Reader = strings.NewReader(seed.TablesCSV)
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
	}

	d, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()

	n, err := seed.Tables(ctx, d, r, *replace)
	if err != nil {
		return err
	}
	counts, err := store.New(d.R).CountTablesByCapacity(ctx)
	if err != nil {
		return err
	}
	if *replace {
		fmt.Printf("Masalar değiştirildi: %d masa yüklendi.\nAktif masalar:", n)
	} else {
		fmt.Printf("%d yeni masa eklendi (var olanlara dokunulmadı).\nAktif masalar:", n)
	}
	total := int64(0)
	for _, c := range counts {
		fmt.Printf("  %d kişilik: %d", c.Capacity, c.N)
		total += c.N
	}
	fmt.Printf("  · toplam %d\n", total)
	return nil
}

const backupUsage = `kullanım:
  app backup --dir KLASÖR [--keep 14]   tarihli yedek al, eskileri sil
  app backup --out DOSYA                tek dosyaya yedek al
  app backup --verify DOSYA             bir yedeğin sağlam olduğunu kontrol et`

func cmdBackup(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	out := fs.String("out", "", "yedek dosyası")
	dir := fs.String("dir", "", "yedek klasörü")
	keep := fs.Int("keep", 14, "klasörde tutulacak yedek sayısı (0: hepsi)")
	verify := fs.String("verify", "", "kontrol edilecek yedek dosyası")
	if err := fs.Parse(args); err != nil {
		return err
	}

	switch {
	case *verify != "" && *out == "" && *dir == "":
		if err := db.Verify(ctx, *verify); err != nil {
			return err
		}
		fmt.Println("yedek sağlam:", *verify)
	case *out != "" && *dir == "" && *verify == "":
		if err := db.Backup(ctx, cfg.DBPath, *out); err != nil {
			return err
		}
		fmt.Println("yedek alındı:", *out)
	case *dir != "" && *out == "" && *verify == "":
		file, removed, err := db.BackupDir(ctx, cfg.DBPath, *dir, *keep, time.Now().In(cfg.Location))
		if err != nil {
			return err
		}
		fmt.Printf("yedek alındı: %s (%d eski yedek silindi)\n", file, len(removed))
	default:
		return errors.New(backupUsage)
	}
	return nil
}

const userUsage = `kullanım:
  app user add --email E --name "Ad Soyad" [--password-stdin]
  app user passwd --email E [--password-stdin]
  app user disable --email E
  app user enable --email E
  app user list`

func cmdUser(ctx context.Context, cfg *config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New(userUsage)
	}
	sub := args[0]
	fs := flag.NewFlagSet("user "+sub, flag.ContinueOnError)
	email := fs.String("email", "", "e-posta")
	name := fs.String("name", "", "ad soyad")
	pwStdin := fs.Bool("password-stdin", false, "şifreyi stdin'den oku (betikler için)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if sub != "list" && *email == "" {
		return errors.New(userUsage)
	}

	// Ask for the password before opening the DB so a typo doesn't hold anything open.
	var password string
	if sub == "add" || sub == "passwd" {
		var err error
		if password, err = readPassword(*pwStdin); err != nil {
			return err
		}
	}

	d, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()

	switch sub {
	case "add":
		u, err := auth.CreateUser(ctx, d, *name, *email, password)
		if err != nil {
			return err
		}
		fmt.Printf("kullanıcı eklendi: #%d %s <%s>\n", u.ID, u.Name, u.Email)
	case "passwd":
		if err := auth.SetPassword(ctx, d, *email, password); err != nil {
			return err
		}
		fmt.Println("şifre güncellendi, açık oturumlar kapatıldı")
	case "disable", "enable":
		if err := auth.SetActive(ctx, d, *email, sub == "enable"); err != nil {
			return err
		}
		fmt.Println("kullanıcı", map[bool]string{true: "etkinleştirildi", false: "devre dışı bırakıldı"}[sub == "enable"])
	case "list":
		users, err := store.New(d.R).ListUsers(ctx)
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tAD\tE-POSTA\tDURUM\tOLUŞTURMA")
		for _, u := range users {
			state := "aktif"
			if u.IsActive == 0 {
				state = "kapalı"
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", u.ID, u.Name, u.Email, state,
				time.Unix(u.CreatedAt, 0).In(cfg.Location).Format("2006-01-02 15:04"))
		}
		return tw.Flush()
	default:
		return errors.New(userUsage)
	}
	return nil
}

func readPassword(fromStdin bool) (string, error) {
	if fromStdin || !term.IsTerminal(int(os.Stdin.Fd())) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !(errors.Is(err, io.EOF) && line != "") {
			return "", fmt.Errorf("şifre okunamadı: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fmt.Fprint(os.Stderr, "Şifre: ")
	p1, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Şifre (tekrar): ")
	p2, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(p1) != string(p2) {
		return "", errors.New("şifreler eşleşmiyor")
	}
	return string(p1), nil
}

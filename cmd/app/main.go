// Command app is the whole reservation system: HTTP server and admin CLI in one binary.
//
//	app serve               start the web server
//	app migrate             apply database migrations
//	app seed tables         load internal/seed/masalar.csv into restaurant_tables
//	app user add|passwd|disable
//	app backup --dir DIR    consistent SQLite snapshot with rotation
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // Europe/Istanbul must resolve even without system zoneinfo

	"reservation/internal/config"
	"reservation/internal/httpapi"
)

const usage = `kullanım: app <komut>

komutlar:
  serve      web sunucusunu başlat
  migrate    veritabanı şemasını güncelle
  seed       başlangıç verisi yükle (seed tables)
  user       kullanıcı yönetimi (add | passwd | disable)
  hold       masaları bir organizasyonda "Rezerve" olarak ayır
  backup     veritabanı yedeği al
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd := os.Args[1]; cmd {
	case "serve":
		err = cmdServe(ctx, cfg)
	case "migrate":
		err = cmdMigrate(ctx, cfg)
	case "seed":
		err = cmdSeed(ctx, cfg, os.Args[2:])
	case "user":
		err = cmdUser(ctx, cfg, os.Args[2:])
	case "hold":
		err = cmdHold(ctx, cfg, os.Args[2:])
	case "backup":
		err = cmdBackup(ctx, cfg, os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "bilinmeyen komut %q\n\n%s", cmd, usage)
		os.Exit(2)
	}

	if err != nil {
		slog.Error("çıkış", "err", err)
		os.Exit(1)
	}
}

func cmdServe(ctx context.Context, cfg *config.Config) error {
	d, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()
	return httpapi.Serve(ctx, cfg, d)
}

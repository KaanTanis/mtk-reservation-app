# Rezervasyon

Özel organizasyonlar (yılbaşı programı gibi) için masa planlı rezervasyon uygulaması. Go + SQLite + React, tek binary.

## Geliştirme

Gerekenler: Go 1.26+, Node 22+. İlk seferde önce arayüzü derleyin (Go derlemesi bunu bekler):

```bash
make web
```

```bash
go run ./cmd/app seed tables
```

```bash
go run ./cmd/app user add --email siz@ornek.com --name "Adınız"
```

```bash
make dev
```

Arayüz: http://localhost:5173 (API 8080'de). Veritabanı: `data/app.db`.

| Komut | İş |
|---|---|
| `make test` | Go testleri |
| `make e2e` | Mobil duman testi (yüklü Google Chrome gerekir) |
| `make build` | `bin/app` tek dosya |
| `make release ARCH=amd64` | Linux binary |
| `make sqlc` | SQL sorgularından Go kodu üret |

## Belgeler

- [Plan ve kararlar](docs/PLAN.md)
- [Yol haritası ve ne yapıldı](docs/ROADMAP.md)
- [Canlıya alma ve işletim](docs/DEPLOY.md)

# Rezervasyon

Özel organizasyonlar (yılbaşı programı gibi) için masa planlı rezervasyon uygulaması. Go + SQLite + React, tek binary.

## Ekran görüntüleri

![Organizasyonlar](docs/screenshots/01-organizasyonlar.png)
**Organizasyonlar** — yaklaşan etkinlikler, masa doluluk çubuğu ve kişi sayıları bir bakışta.

![Kayıt listesi](docs/screenshots/02-organizasyon-detay.png)
**Kayıt listesi** — isim/telefon/masa araması, opsiyon/kesin filtreleri, tek tıkla kesinleştirme.

![Salon görünümü](docs/screenshots/03-salon.png)
**Salon görünümü** — kroki üstünde opsiyon (turuncu) ve kesin (gri) masalar; liste ile plan birbirine bağlı.

![Misafir salon planı](docs/screenshots/04-misafir-salon.png)
**Misafir ekranı** — giriş gerekmez; misafir salon planını görür, kaydını özel bağlantısından açar (`/salon`, `/r/:token`).

## Nasıl çalışır

- Organizasyon aç, misafirleri masalara yerleştir (listeden ya da krokiden).
- Opsiyon kayıtlar tek tıkla kesinleşir; aynı masaya çakışan kayıt girilemez.
- Misafire özel bağlantı gönderilir; misafir kaydını ve salon planını girişsiz görür.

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
| `npm --prefix web run shots` | Deneme sunucusundan README ekran görüntülerini tazele |
| `make build` | `bin/app` tek dosya |
| `make release ARCH=amd64` | Linux binary |
| `make sqlc` | SQL sorgularından Go kodu üret |

## Belgeler

- [Plan ve kararlar](docs/PLAN.md)
- [Yol haritası ve ne yapıldı](docs/ROADMAP.md)
- [Canlıya alma ve işletim](docs/DEPLOY.md)

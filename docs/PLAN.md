# Plan ve kararlar

Özel organizasyonlar (yılbaşı programı gibi) için masa planlı rezervasyon uygulaması. Personel telefondan kullanır; misafir kendi kaydını özel bir linkten görür. İlerleme: [ROADMAP.md](ROADMAP.md).

## Kurallar

- Her şey bir **organizasyona** bağlıdır. Saat ve süre yoktur; masa organizasyon boyunca ayrılır.
- Kayıt durumları: **Opsiyon** (kapora bekliyor) ⇄ **Kesin**. İkisi de **İptal** edilebilir; iptal geri alınmaz.
- Bir organizasyonda bir masanın en fazla bir aktif (iptal olmayan) kaydı olur.
- Bir kayıt birden çok masa alabilir. Kapasite yetmezse gerekçe istenir; dolu masa hiçbir şekilde verilemez.
- Kaydı olan organizasyon silinmez.
- Her kullanıcı yöneticidir; rol ve yetki yoktur. Kullanıcılar komut satırından eklenir.

## Teknoloji

| Katman | Seçim |
|---|---|
| Sunucu | Go, stdlib `net/http` |
| Veritabanı | SQLite (`modernc.org/sqlite`), sorgular sqlc ile |
| Arayüz | Vite, React 19, TypeScript, Tailwind 4, TanStack Query (15 sn yenileme) |
| Paket | `go:embed` ile tek binary |
| İşletim | systemd, ters proxy, günlük yedek ([DEPLOY.md](DEPLOY.md)) |

Framework, ORM, Redis ve rol sistemi eklenmez.

## Veri

Tablolar: `users`, `sessions`, `restaurant_tables`, `events`, `reservations`, `reservation_tables`, `share_tokens`. Şema: [0001_init.sql](../internal/db/migrations/0001_init.sql).

- Organizasyon tarihi `YYYY-MM-DD` metin; zaman damgaları UTC unix saniye; arayüzde Europe/Istanbul.
- Yazmalar tek bağlantılı havuzda `BEGIN IMMEDIATE` içinde yapılır. Tek aktif kayıt kuralını ayrıca `reservation_tables` üzerindeki kısmi UNIQUE index garanti eder.

## Salon planı

55 masa: 15 adet 6 kişilik, 23 adet 4 kişilik, 17 adet 2 kişilik. Başlangıç verisi [masalar.csv](../internal/seed/masalar.csv), koordinatlar [krokiyle](reference/salon-kroki.jpg) birebir (`viewBox 0 0 857 542`). Yerleşim uygulama içindeki düzenleyiciden değiştirilir; masa silinmez, pasifleştirilir.

## API

Aksi belirtilmedikçe oturum gerekir. Hepsi `/api` altındadır.

| Uç | İş |
|---|---|
| `POST /login`, `POST /logout`, `GET /me` | Oturum (giriş hız sınırlı) |
| `GET /events`, `POST /events` | Organizasyonlar |
| `GET`, `PUT`, `DELETE /events/{id}` | Tek organizasyon |
| `POST /events/{id}/reservations` | Yeni kayıt |
| `GET`, `PUT /reservations/{id}` | Kayıt |
| `POST /reservations/{id}/status` | Durum değiştir |
| `GET`, `POST`, `DELETE /reservations/{id}/share` | Misafir linki |
| `GET /tables`, `PUT /tables/layout` | Masalar ve yerleşim |
| `GET /public/r/{token}` | Misafirin kaydı (oturumsuz) |
| `GET /public/floor-plan` | Mekan adı ve yerleşim (oturumsuz) |

Hata biçimi: `{"error": {"code", "message", "details"}}`. Önemli kodlar: `validation`, `table_conflict` (409), `capacity_short`, `invalid_transition`, `event_not_empty` (409).

## Güvenlik ve gizlilik

- Parola bcrypt ile, oturum ve paylaşım tokenları SHA-256 özetiyle saklanır.
- Public uçlar telefon, iç not ve iç ID döndürmez; ad "Ahmet Y." biçiminde kısaltılır; doluluk gösterilmez.
- Misafir linki organizasyondan 30 gün sonra sona erer; yenilenince eskisi çalışmaz.

## İşletmeyle netleşecekler

- Masa numaraları salondaki fiziki numaralarla uyuşuyor mu?
- Krokide 11 numaralı masanın kırmızı sandalyeleri ne anlama geliyor?
- Kişisel veriler ne kadar süre saklanacak (KVKK)?

## Kapsam dışı

Ödeme, SMS veya WhatsApp API'si, misafirin kendi kendine rezervasyonu, çoklu şube, anlık bağlantı (websocket), analitik.

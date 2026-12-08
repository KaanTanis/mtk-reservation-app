# Masa Planlı Rezervasyon Sistemi — Uygulama Planı (KİLİTLİ)

> **2026-12-08 güncellemesi:** Uygulama özel organizasyonlara (yılbaşı programı vb.) yönelik minimal bir uygulamaya dönüştürüldü. Saat, süre ve gün görünümü kaldırıldı; masa organizasyon boyunca ayrılır. Güncel kapsam ROADMAP F10'dadır. Aşağıdaki saat/çakışma aralığı/iş günü anlatımları tarihsel kayıttır.

> Kaynak: `~/Downloads/deep-research-report.md` (ChatGPT derin araştırma, Laravel/PHP odaklı).
> Bu doküman o raporun **doğru kısımlarını korur**, PHP'ye bağlı kısımlarını Go'ya çevirir ve
> "hızlıca canlıya çık" hedefi için kapsamı budar. İlerleme takibi: [ROADMAP.md](ROADMAP.md).

---

## 1. Ne yapıyoruz (tek paragraf)

Tek salonlu restoran için, personelin telefondan/tabletten kullandığı bir **rezervasyon paneli**:
günlük liste (Excel hissi) + aynı verinin **SVG salon planı** üzerinde görünmesi. Tarih/saat/kişi
seçilince uygun masalar planda yanar, dokunarak bir veya birden çok masa seçilir, kaydedilir.
Aynı masaya çakışan rezervasyon **sunucuda transaction içinde** reddedilir. Müşteriye
rezervasyonunu ve salon yerleşimini gösteren **paylaşılabilir link** üretilir.

## 2. Teknoloji yığını — KİLİTLİ KARAR

| Katman | Seçim | Neden |
|---|---|---|
| Backend dili | **Go** (güncel kararlı sürüm) | Tek binary deploy, hızlı derleme, SQLite + HTTP için stdlib yeterli |
| Framework | **Yok — stdlib `net/http`** (Go 1.22+ `ServeMux` method/path pattern) | Goravel ("Laravel for Go") bu ölçekte sadece katman ekler; 15 civarı endpoint için router gereksiz |
| Veritabanı | **SQLite** — `modernc.org/sqlite` (saf Go, CGO yok) | Tek dosya, çapraz derleme sorunsuz, 55 masa / birkaç personel için fazlasıyla yeterli |
| SQL erişimi | **sqlc** (SQL → tip güvenli Go kodu) | ORM yok, sorgular açık, derleme zamanında yakalanan hatalar |
| Migration | Gömülü `.sql` dosyaları + `PRAGMA user_version` ile ~40 satırlık runner | Ek bağımlılık yok |
| Auth | Kendi oturum tablosu + `bcrypt` + HttpOnly/Secure/SameSite=Lax cookie | Herkes admin → rol/policy yok |
| CSRF | SameSite=Lax cookie + mutasyonlarda `Origin`/`Sec-Fetch-Site` kontrolü | JSON API + aynı origin; token yönetimine gerek yok |
| Rate limit | `golang.org/x/time/rate`, IP başına (login + public link) | |
| Frontend | **Vite + React 19 + TypeScript + Tailwind 4** | SVG plan editörü (sürükle/döndür) ve pan/zoom için en rahat ekosistem |
| Veri çekme | **TanStack Query** (15 sn polling) | Websocket yerine; birden çok personel güncel veriyi görür |
| Yönlendirme | `react-router` | |
| Pan/zoom | `react-zoom-pan-pinch` | Mobil pinch hazır |
| Tarih | `date-fns` + `@date-fns/tz` | DB'de UTC, ekranda Europe/Istanbul |
| Paketleme | `go:embed` ile `web/dist` binary içine | **Tek dosya deploy**, prod'da Node yok |
| Sunucu | Linux VPS + **Caddy** (otomatik HTTPS) + systemd | Nginx/PHP-FPM yerine 5 satır config |
| Yedek | `app backup` komutu (`VACUUM INTO`) + systemd timer + sunucu dışı şifreli kopya (rclone). Bkz. [DEPLOY.md](DEPLOY.md) | |
| Test | `go test` (domain + HTTP + eşzamanlılık), Playwright ile 1 duman testi | |

### Neden Rust değil?
Rust (Axum/Loco) teknik olarak mümkün; fakat derleme süresi, `sqlx`/SeaORM kurulumu ve async
ekosistemi bu projede **hız kazandırmaz**, sadece süre ekler. Darboğaz CPU değil, ürün doğruluğu.
Go aynı "tek binary + güvenli tip" avantajını çok daha hızlı geliştirme ile verir.

### Neden Inertia yok?
Raporun Inertia'yı seçme sebebi Laravel'in resmi adaptörüydü. Go'da adaptörler topluluk projesi.
Bunun yerine **aynı binary'den servis edilen SPA + küçük JSON API** — aynı origin, aynı cookie,
ayrı deploy yok. Pratikte Inertia ile aynı sadelik.

## 3. Rapordan neyi aldık, neyi attık

**Aynen korunanlar (doğru ve kritik):**
- Çakışma kuralı: `yeniBaşlangıç < mevcutBitiş AND yeniBitiş > mevcutBaşlangıç` (uç uca değen çakışma değildir).
- Çakışmayı bloke eden durumlar: `pending`, `confirmed`, `seated`. `cancelled/completed/no_show` bloke etmez.
- Kontrol **yazma transaction'ı içinde** tekrar yapılır (UI kontrolüne güvenilmez).
- SQLite: WAL, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=FULL`, DB yerel diskte.
- Bir rezervasyon → N masa (`reservation_tables`), kapasite yetmezse **uyarı + gerekçe** ile geçilebilir; masa çakışması asla geçilemez.
- Share token: 32 byte random, URL'de düz, DB'de yalnızca SHA-256; yenile/iptal; `noindex`; minimum veri.
- Public salon planı: isim/doluluk göstermez, sadece yerleşim + masa no + kapasite.
- Masa geometrisi DB'de, plan SVG olarak koddan değil veriden çizilir.
- Zaman: DB'de UTC, arayüzde Europe/Istanbul.

**Basitleştirilen / atılanlar (hız için):**
| Rapordaki | Bizde |
|---|---|
| Admin / Personel rolleri, Policies | **Yok.** Her kullanıcı her şeyi yapar. |
| Kullanıcı yönetim ekranı | **Yok.** `app user add <email>` CLI komutu yeter. |
| Ayrı `customers` tablosu + müşteri sayfası | Misafir adı/telefonu rezervasyonda; "geçmiş" = aynı normalize telefonla sorgu. |
| `zones` tablosu | `restaurant_tables.group_name` metin alanı yeterli. |
| `audit_logs` | Yalnız `created_by/updated_by` + `reservation_status_history`. |
| `settings` tablosu + ekran | Ortam değişkeni / config (süre, buffer, açılış saatleri). |
| Haftalık görünüm | Faz sonrası (günlük + tarih geçişi yeter). |
| Masa birleştirme kombinasyonları, masa bloklama | Faz sonrası. |
| Fortify, password reset e-postası | CLI ile şifre sıfırlama. |

## 4. Krokiden çıkan kesin bilgi (rapordaki belirsizlik çözüldü)

Kroki ([reference/salon-kroki.jpg](reference/salon-kroki.jpg), 857×542 px) tek tek sayıldı:

| Kapasite | Adet | Yerleri |
|---|---:|---|
| 6 kişilik | **15** | Üst sıra 1–8 + sol duvar 7 masa |
| 4 kişilik | **23** | Sol dörtlü sütun 4, sol çapraz 5, orta ızgara 9 (3×3), kolon yanı çapraz 2, sağ duvar 3 |
| 2 kişilik | **17** | Sol ikili sütun 4, sağ çapraz ikililer 9, sağ ikililer 4 |
| **Toplam** | **55** | Müşterinin verdiği 17×2 + 23×4 + 15×6 ile **birebir uyuşuyor** |

- Üstteki **1–8 masa numarasıdır** (6 kişilik). Diğerleri 9–55 olarak numaralandı: [internal/seed/masalar.csv](../internal/seed/masalar.csv).
- Sabit öğeler (masa değil): **SAHNE**, **BAR**, 3 siyah daire = **kolon**, alt sağ = mutfak/servis (kapalı alan), sol alt merdiven.
- Koordinatlar krokinin piksel sisteminde (`viewBox="0 0 857 542"`) — kroki editörde arka plana **1:1** oturur, ince ayar sürükleyerek yapılır.
- Masa 11'in sandalyeleri kırmızı → anlamı işletmeye sorulacak (VIP? rezervasyona kapalı?).

## 5. Mimari

```
reservation/
├── cmd/app/main.go            # serve | migrate | user add | user passwd | backup | seed
├── internal/
│   ├── db/                    # bağlantı (read pool + tek writer), pragmalar, migration runner
│   │   ├── migrations/*.sql
│   │   └── queries/*.sql      # sqlc girdisi → db/sqlc/ (üretilen kod)
│   ├── booking/               # SAF domain: overlap, durum makinesi, kapasite, telefon normalize
│   ├── auth/                  # login, oturum, middleware, rate limit
│   ├── share/                 # token üret/hash/doğrula
│   └── httpapi/               # handler'lar, JSON yardımcıları, SPA fallback
├── web/                       # Vite + React app
│   └── src/{pages,components/floor-plan,api,lib}
├── docs/
├── Makefile                   # dev, build, test, sqlc
└── sqlc.yaml
```

### SQLite eşzamanlılık deseni (rezervasyon doğruluğunun kalbi)
```
readDB  = sql.Open(... "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
writeDB = sql.Open(... aynı + "&_txlock=immediate"); writeDB.SetMaxOpenConns(1)

CreateReservation:
  tx := writeDB.BeginTx()        // BEGIN IMMEDIATE → yazma kilidi en başta alınır
  conflicts := query(tx, masaIDs, start-buffer, end+buffer)
  if conflicts → rollback, HTTP 409 {conflicting_table_ids}
  insert reservation, reservation_tables, status_history
  commit
```
Tek writer bağlantısı + `BEGIN IMMEDIATE` = iki personel aynı masaya aynı anda bassa da **yalnızca biri** kazanır.

### Veri modeli (MVP)
```sql
users(id, name, email UNIQUE, password_hash, is_active, created_at)
sessions(token_hash PK, user_id, expires_at, created_at)

restaurant_tables(id, code UNIQUE, capacity>0, shape 'rect'|'square'|'round',
                  cx, cy, width, height, rotation, group_name,
                  is_active, is_reservable, note, updated_at)

reservations(id, guest_name, guest_phone, phone_normalized, party_size>0,
             starts_at INTEGER /*unix UTC*/, ends_at INTEGER, CHECK(ends_at>starts_at),
             status, public_note, internal_note, capacity_override_reason,
             created_by, updated_by, created_at, updated_at)
  INDEX(starts_at, ends_at), INDEX(phone_normalized)

reservation_tables(reservation_id, table_id, PK(reservation_id, table_id))  INDEX(table_id)
reservation_status_history(id, reservation_id, from_status, to_status, changed_by, created_at)
share_tokens(id, reservation_id, token_hash UNIQUE, revoked_at, last_accessed_at, created_at)
```
Zamanlar **unix saniye (INTEGER, UTC)** — karşılaştırma ve indeks için en sade hali.

**Tarih/saat sözleşmesi:** istemci `date` (iş günü) + `time` ("HH:MM", İstanbul) gönderir, dönüşümü sunucu yapar
(`booking.Clock`). Gece yarısını geçen işletmede (kapanış < açılış) gün sınırı kapanış saatidir: 8 Aralık + 01:00
= 9 Aralık 01:00 ve 8 Aralık listesinde görünür. Yanıtlar `date`, `time`, `end_time` ve RFC3339 `starts_at` içerir;
istemcinin saat dilimi kütüphanesine ihtiyacı yoktur.

**Hata sözleşmesi:** `{"error": {"code", "message", "details?"}}` — `validation` (422, `details.fields`),
`table_conflict` (409, `details.table_codes`), `capacity_short` (422; `capacity_override_reason` ile tekrar gönderilir),
`invalid_transition` (422), `not_found` (404), `unauthorized` (401), `rate_limited` (429).

### Durum makinesi
```
pending → confirmed | cancelled
confirmed → seated | cancelled | no_show
seated → completed
```

### API (hepsi `/api`, `auth` gerekli — aksi belirtilmedikçe)
```
POST   /api/login                     (public, rate limited)
POST   /api/logout
GET    /api/me

GET    /api/tables                    masalar + geometri
PATCH  /api/tables/{id}               konum/boyut/rotasyon/kapasite/aktiflik
PUT    /api/tables/layout             editörden toplu kaydet

GET    /api/availability?date=YYYY-MM-DD&time=HH:MM&duration=&party=&exclude=
       → {tables: [{id, code, capacity, state: free|busy|too_small|unavailable, reservation_ids?}]}

GET    /api/reservations?date=YYYY-MM-DD&q=   (date yoksa + q varsa: tüm günlerde arama)
POST   /api/reservations              409 on conflict, 422 on validation
GET    /api/reservations/{id}
PUT    /api/reservations/{id}             tüm form gönderilir; durum değişmez
POST   /api/reservations/{id}/status  {to}
GET    /api/guests/history?phone=

POST   /api/reservations/{id}/share   yeni token (eskisi iptal) → {url}
DELETE /api/reservations/{id}/share

GET    /api/public/r/{token}          (public, rate limited, noindex)
GET    /api/public/floor-plan         (public) geometri + kapasite, doluluk YOK
GET    /healthz
```
SPA rotaları: `/login`, `/` (bugün), `/rezervasyon/yeni`, `/rezervasyon/:id`, `/plan`, `/plan/duzenle`, `/r/:token`, `/salon`.

### Ekranlar (6 adet)
1. **Giriş**
2. **Bugün / Gün görünümü** — üstte tarih seçici; masaüstünde sol plan + sağ liste, mobilde sekme (Liste | Plan). Liste satırı: saat · isim · kişi · masa · durum rozeti · hızlı durum butonları.
3. **Yeni / Düzenle rezervasyon** — sıra: Tarih-Saat → Kişi → (plan/liste ile) Masa seç → Ad + Telefon → Not → Kaydet. Telefon yazınca önceki ziyaret sayısı görünür.
4. **Rezervasyon detay** — durum değiştir, paylaşım linki oluştur/kopyala/WhatsApp'la gönder (`wa.me` linki), iptal.
5. **Plan editörü** — kroki yarı saydam arka planda; masaları sürükle, döndür, kapasite/kod/aktiflik düzenle, kaydet.
6. **Public sayfalar** — `/r/:token` (tek rezervasyon özeti + planda masası vurgulu), `/salon` (genel yerleşim).

### Plan rengi = seçilen zaman için **müsaitlik** (rezervasyon durumu değil)
- Yeşil: uygun · Gri+çizgili: dolu · Turuncu: kapasite yetersiz · Mavi kalın çerçeve: seçili
- Renk yanında masa üstünde metin/ikon da var (renk körlüğü). Masa hit-alanı min 44px.

## 6. Ayarlar (env / config, kodda sabit değil)
```
APP_ADDR=:8080
APP_DB_PATH=/var/lib/rezervasyon/app.db
APP_BASE_URL=https://rez.ornek.com
APP_TZ=Europe/Istanbul
APP_VENUE_NAME="..."
APP_ENV=production        # Secure cookie
APP_TRUST_PROXY=1         # Caddy arkasında: istemci IP X-Forwarded-For'dan
```

## 7. İşletmeye sorulacaklar (geliştirmeyi DURDURMAZ, canlıdan önce netleşsin)
- [ ] Varsayılan oturma süresi kaç dk? (varsayım: 120)
- [ ] Rezervasyonlar arası temizlik payı? (varsayım: 0)
- [ ] Açılış / kapanış saatleri?
- [ ] Masa 11'in kırmızı sandalyeleri ne anlama geliyor?
- [ ] Masa numaralandırması 9–55 böyle uygun mu, yoksa salondaki fiziki numaralar farklı mı?
- [ ] Bar sandalyeleri rezervasyona açık mı? (varsayım: hayır)
- [ ] Paylaşım sayfasında isim tam mı, "Ahmet Y." mi? (varsayım: "Ahmet Y.", telefon gösterilmez)
- [ ] KVKK: kişisel veriler kaç yıl tutulacak? Aydınlatma metni linki?
- [ ] Alan adı + sunucu kimde?

## 8. Kapsam dışı (MVP'de YOK)
SMS/WhatsApp API entegrasyonu, hatırlatma, bekleme listesi, haftalık timeline, online self-servis
rezervasyon, ödeme, POS, çoklu şube, websocket, rol/yetki, analitik, masa kombinasyon kuralları,
masa bloklama, Redis, kuyruk.

## 9. Kabul kriterleri (bitti sayılması için)
1. 8 Aralık 20:00, 4 kişi seçildiğinde planda uygun masalar yanar; birine dokunup kaydedebilirim.
2. Aynı masaya kesişen ikinci rezervasyon **409** ile reddedilir; 18:00–20:00 ile 20:00–22:00 çakışmaz.
3. İki eşzamanlı istekten **tam olarak biri** başarılı olur (otomatik test kanıtlar).
4. İptal edilmiş rezervasyon masayı bloke etmez.
5. Bir rezervasyona 2+ masa atanabilir; toplam kapasite yetmezse uyarı + gerekçe ister.
6. Share link yalnız o rezervasyonu, iç not/telefon olmadan gösterir; DB'de token düz metin yok; yenileyince eski link 404.
7. Public salon planı isim ve doluluk göstermez.
8. Editörde masa taşınınca kod değişmeden tüm planlarda yeni yerinde görünür.
9. 375px genişlikte yatay taşma yok; plan pinch-zoom/pan yapılır; liste alternatifi var.
10. Europe/Istanbul 20:00 → DB'de 17:00 UTC → ekranda tekrar 20:00.
11. Tek binary + Caddy ile HTTPS üzerinde çalışıyor, günlük yedek alınıyor ve **bir kez geri yükleme denendi**.

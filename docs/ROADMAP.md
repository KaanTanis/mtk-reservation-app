# Yol Haritası — Fazlar ve Checklist

> Kurallar: [PLAN.md](PLAN.md) kilitli karar dokümanıdır. Bir madde bitince `[ ]` → `[x]` yapılır ve
> fazın sonundaki **"Ne yaptık"** satırına 1–2 cümle + tarih yazılır. Bir faz, **Çıkış kriteri**
> sağlanmadan kapanmaz. Sıra önemlidir: her faz bir öncekinin üstüne çalışan bir şey ekler.

## Genel durum

| Faz | Konu | Tahmini | Durum |
|---|---|---|---|
| F0 | İskelet ve geliştirme ortamı | 0.5 gün | ✅ |
| F1 | Veritabanı, migration, seed, CLI | 0.5 gün | ✅ |
| F2 | Giriş / oturum | 0.5 gün | ✅ |
| F3 | Rezervasyon çekirdeği (domain + API + testler) | 1.5 gün | ✅ |
| F4 | Arayüz: gün görünümü + rezervasyon formu | 1.5 gün | ✅ |
| F5 | SVG salon planı + masa seçimi | 1.5 gün | ✅ |
| F6 | Plan editörü | 1 gün | ✅ |
| F7 | Paylaşım linkleri + public salon planı | 0.5 gün | ✅ |
| F9 | Arayüz yeniden tasarımı (mobil öncelik, sade kullanım) | 1 gün | ✅ |
| F10 | Organizasyon odaklı yeniden yapılanma | 1 gün | ✅ |
| F8 | Canlıya alma, yedek, son kontrol | 1 gün | 🟨 hazırlık tamam, sunucu bekliyor |
| | **Toplam** | **~8–9 iş günü** | |

Durum simgeleri: ⬜ başlamadı · 🟨 sürüyor · ✅ bitti

---

## F0 — İskelet ve geliştirme ortamı
**Amaç:** `make dev` ile Go API + Vite aynı anda çalışsın, `make build` tek binary üretsin.

- [x] `git init`, `.gitignore` (`/bin`, `web/node_modules`, `web/dist`, `*.db*`, `.env`)
- [x] `go mod init` ; klasörler: `cmd/app`, `internal/{db,booking,auth,share,httpapi}`
- [x] `cmd/app/main.go`: alt komut iskeleti (`serve`, `migrate`, `user`, `backup`, `seed`)
- [x] `web/`: Vite + React 19 + TS + Tailwind 4 + react-router + TanStack Query kurulumu
- [x] Vite dev proxy: `/api` → `localhost:8080`
- [x] `internal/httpapi`: `go:embed web/dist` + SPA fallback (bilinmeyen yol → `index.html`), `/healthz`
- [x] `Makefile`: `dev`, `build` (önce `web` build, sonra `go build`), `test` — `sqlc` hedefi F1'de sqlc.yaml ile eklenecek
- [x] Config: env değişkenlerini okuyan tek `Config` struct (PLAN §6)
- [x] Tarayıcıda boş "Merhaba" sayfası hem dev'de hem `./bin/app serve` ile açılıyor

**Çıkış kriteri:** `make build && ./bin/app serve` → `http://localhost:8080` React sayfasını gösteriyor, `/healthz` 200.
**Ne yaptık:** (2026-12-08) Go 1.25 modülü + stdlib sunucu (`/healthz`, `/api/*` JSON 404, SPA fallback, güvenlik header'ları, graceful shutdown), env tabanlı `Config`, CLI iskeleti. `web/`: Vite 8 + React 19 + TS + Tailwind 4 + react-router + TanStack Query, `go:embed` ile 5.8 MB tek binary. `make dev|build|release|test`. Testler yeşil; binary ve Vite proxy tarayıcıda doğrulandı.

---

## F1 — Veritabanı, migration, seed, CLI
**Amaç:** Şema hazır, 55 masa yüklü, kullanıcı CLI ile eklenebiliyor.

- [x] `internal/db`: read pool + tek bağlantılı write pool (`_txlock=immediate`), pragmalar: WAL, foreign_keys, busy_timeout=5000, synchronous=FULL
- [x] Açılışta pragma değerlerini **doğrulayan** kontrol (foreign_keys gerçekten 1 mi?)
- [x] Migration runner (`PRAGMA user_version`, gömülü `migrations/*.sql`)
- [x] `0001_init.sql`: PLAN §5 veri modeli (tüm tablolar, CHECK'ler, indeksler)
- [x] `sqlc.yaml` + ilk sorgular (tables, users, sessions) → `make sqlc` çalışıyor
- [x] `app seed tables`: [internal/seed/masalar.csv](../internal/seed/masalar.csv) → `restaurant_tables` (idempotent: varsa atla)
- [x] `app user add --email --name` (şifreyi terminalden gizli sorar), `app user passwd`, `app user disable`
- [x] Test: migration boş DB'de ve ikinci kez çalıştırılınca sorunsuz

**Çıkış kriteri:** `app migrate && app seed tables && app user add ...` sonrası `SELECT capacity, count(*) ... GROUP BY capacity` → 2:17, 4:23, 6:15.
**Ne yaptık:** (2026-12-08) `internal/db`: tek bağlantılı writer (`BEGIN IMMEDIATE`) + `query_only` okuma havuzu, açılışta pragma doğrulaması, `WriteTx`; `user_version` tabanlı gömülü migration runner. `0001_init.sql` tüm MVP şeması (STRICT tablolar, tek aktif share token için partial unique index). sqlc → `internal/db/store`. Masa CSV'si binary'ye gömülmek için `internal/seed/`'e taşındı. CLI: `migrate`, `seed tables [--file]`, `user add|passwd|enable|disable|list` (`--password-stdin` destekli); `serve` açılışta migration uygular, `/healthz` DB'yi de kontrol eder. Testler: migration idempotent, FK zorunlu, okuma havuzu yazamaz, rollback, 50 goroutine check-then-act yarışsız (`-race`), seed 17/23/15 + editör değişikliği re-seed'de korunur, kullanıcı yaşam döngüsü. Not: `x/crypto` Go 1.26 istediği için go.mod 1.26'ya yükseldi.

---

## F2 — Giriş / oturum
**Amaç:** Sadece giriş yapmış kişi panele erişir. Rol yok.

- [x] `POST /api/login`: bcrypt kontrol, 32 byte random oturum token'ı, DB'de SHA-256 hash, cookie `HttpOnly; Secure(prod); SameSite=Lax; 30 gün`
- [x] `POST /api/logout`, `GET /api/me`
- [x] `requireAuth` middleware (`/api/*` için; public olanlar hariç)
- [x] Mutasyon isteklerinde `Origin` / `Sec-Fetch-Site` kontrolü (CSRF)
- [x] Login için IP başına rate limit (örn. 5/dk)
- [x] Süresi dolan oturumları temizleme (açılışta + günde bir)
- [x] Frontend: `/login` sayfası, `useMe()` ile korumalı rota, çıkış butonu
- [x] Testler: yanlış şifre 401, oturumsuz `/api/reservations` 401, logout sonrası cookie geçersiz

**Çıkış kriteri:** Tarayıcıda giriş → panel; çıkış → login'e döner; testler yeşil.
**Ne yaptık:** (2026-12-08) `internal/auth/session.go`: 256-bit token, DB'de SHA-256, 30 günlük oturum, bilinmeyen e-postada da bcrypt çalışır (zamanlama sızıntısı yok), pasif kullanıcı giremez. HTTP: `POST /api/login` (IP başına 5/dk, 429 + Retry-After), `POST /api/logout`, `GET /api/me` (`{user, venue}`), `requireAuth`. CSRF için Go 1.25'in yerleşik `http.CrossOriginProtection`'ı + JSON-only gövde (`readJSON`, 1 MB sınır, bilinmeyen alan reddi). Süresi dolan oturumlar açılışta ve günde bir silinir. `APP_TRUST_PROXY=1` ile istemci IP'si Caddy'nin X-Forwarded-For'undan. Frontend: `api()` istemcisi (Türkçe hata), `useMe/useLogin/useLogout`, `RequireAuth` (`/login?next=`), `AppShell` + Çıkış; herhangi bir 401 oturumu düşürüp login'e atar. Testler + tarayıcıda: yönlendirme, yanlış şifre mesajı, giriş → next'e dönüş, HttpOnly cookie, yenilemede oturum korunur, çıkış sonrası /api/me 401.

---

## F3 — Rezervasyon çekirdeği (EN KRİTİK FAZ)
**Amaç:** Çift rezervasyon imkânsız; tüm iş kuralları test edilmiş API.

**Domain (`internal/booking`, saf fonksiyonlar, DB'siz):**
- [x] `Overlaps(aStart,aEnd,bStart,bEnd)` + buffer uygulaması
- [x] Durum makinesi: izinli geçişler tablosu, `CanTransition(from,to)`
- [x] `BlockingStatuses = {pending, confirmed, seated}`
- [x] Kapasite kontrolü: `sum(capacity) < party` → uyarı; gerekçe yoksa 422
- [x] `NormalizePhone`: `0532 123 45 67`, `+90 532...`, `5321234567` → `+905321234567`
- [x] Zaman: İstanbul yerel tarih+saat → UTC unix ve geri; gün aralığı (`date` → [00:00, 24:00) yerel). Gece yarısını geçen rezervasyon (01:00) doğru güne düşsün

**API:**
- [x] `GET /api/availability` — her aktif+rezerve edilebilir masa için `free|busy|too_small`
- [x] `POST /api/reservations` — validasyon → `BEGIN IMMEDIATE` → çakışma tekrar kontrol → insert + `reservation_tables` + status_history → commit. Çakışmada **409** + çakışan masa ID'leri
- [x] `PUT /api/reservations/{id}` (tüm form) — aynı akış, kendi kaydını çakışma hesabından hariç tutar
- [x] `POST /api/reservations/{id}/status` — geçersiz geçiş 422, history kaydı
- [x] `GET /api/reservations?date=&q=` (isim/telefon arama), `GET /api/reservations/{id}`
- [x] `GET /api/guests/history?phone=` — aynı telefonla önceki rezervasyon sayısı + son 5
- [x] Validasyon: ad zorunlu ≤100, telefon zorunlu, kişi 1–40, süre 15–720 dk, ≥1 masa, masa aktif & rezerve edilebilir, notlar ≤1000/2000

**Testler (`go test ./...`):**
- [x] Overlap: kesişen, kapsayan, uç uca değen (çakışmaz), buffer'lı
- [x] İptal / tamamlanan / no_show bloke etmez
- [x] Çoklu masa rezervasyonu; masalardan biri doluysa tamamı reddedilir
- [x] Pasif / rezerve edilemez masa reddedilir
- [x] **Eşzamanlılık:** dosya tabanlı DB, 20 goroutine aynı masaya kesişen rezervasyon → tam olarak 1 başarı, 19 × 409, DB'de çift kayıt yok
- [x] Timezone round-trip: İstanbul 20:00 ↔ UTC 17:00
- [x] HTTP: oturumsuz 401, geçersiz gövde 422

**Çıkış kriteri:** Tüm testler yeşil; `curl` ile oluştur → aynı masaya tekrar → 409 görülüyor.
**Ne yaptık:** (2026-12-08) `internal/booking`: saf kurallar (`Overlaps`/`ConflictWindow`, durum makinesi, `NormalizePhone`, iş günü mantıklı `Clock`) + `Service` (Create/Update/ChangeStatus/Get/ListDay/Search/History/GuestHistory/Availability). Tüm yazmalar `WriteTx` (BEGIN IMMEDIATE) içinde: masa kontrolü → kapasite → çakışma sorgusu → insert. API: `GET /api/tables`, `GET /api/availability`, `GET|POST /api/reservations`, `GET|PUT /api/reservations/{id}`, `POST …/status`, `GET /api/guests/history`; hata sözleşmesi PLAN §5'te. Türkçe büyük/küçük harf duyarsız arama için `reservations.search_text` (0001'e eklendi — henüz deploy yoktu; eski dev DB'leri silinmeli). **Yakalanan hata:** sqlc'de `sqlc.slice` numaralı parametrelerden önce gelince 2+ masalı isteklerde çakışma kontrolü yanlış parametreyle çalışıyordu; slice sona alındı, kural CLAUDE.md'ye yazıldı, çoklu masa testi bunu yakalıyor. Testler: overlap/buffer, durum makinesi (bloke etmeyen → bloke eden geçiş yok), telefon, İstanbul↔UTC + gece yarısı, çoklu masa (biri doluysa hiçbiri yazılmaz), pasif masa, kapasite gerekçesi, kendi kaydını hariç tutan update, iptal edilmiş kaydı düzenleme, arama, availability durumları; **iki ayrı DB bağlantısından 20 eşzamanlı istek → tam 1 başarı** (`-race -count=5`). Gerçek binary + curl: 201 → 409 (`Masa 24 bu saatte dolu.`) → uç uca 201; 20 paralel HTTP isteği → 1×201, 19×409, DB'de 1 kayıt; 20:00 → 17:00 UTC.

---

## F4 — Arayüz: gün görünümü + rezervasyon formu
**Amaç:** Plan olmadan da işletme tam kullanabilsin (liste ile masa seçimi).

- [x] Uygulama kabuğu: üst bar (mekan adı, "+ Yeni", Çıkış) + gün sayfasında yapışkan tarih çubuğu (‹ Bugün ›, dokununca takvim) ve arama — **mobil Liste | Plan sekmeleri F5'e kaydırıldı** (plan olmadan sekme anlamsız)
- [x] API istemcisi (`fetch` sarmalayıcı, 401 → login, 409/422 → anlamlı Türkçe mesaj)
- [x] Gün listesi: saate göre sıralı satırlar (saat · ad · kişi · masa(lar) · durum rozeti), iptal edilenler soluk/filtrelenebilir
- [x] Satırda hızlı aksiyonlar: Geldi (seated) · Bitti (completed) · Gelmedi (no_show) · İptal
- [x] Rezervasyon formu (yeni + düzenle): Tarih-Saat → Kişi → Süre (varsayılan) → **masa seçici (liste modu: uygun masalar kapasiteye göre)** → Ad → Telefon (yazdıkça "3 önceki ziyaret") → Müşteri notu / İç not → Kaydet
- [x] Kapasite yetersizse uyarı + gerekçe alanı
- [x] 409 gelirse: "Masa X az önce doldu" + uygunluk listesini yenile
- [x] Rezervasyon detay sayfası: bilgiler, durum geçmişi, düzenle/iptal
- [x] TanStack Query ile 15 sn polling + mutasyon sonrası invalidate
- [x] 375px'de yatay taşma yok kontrolü

**Çıkış kriteri:** Telefondan giriş yapıp liste modunda 4 kişilik rezervasyon oluştur, düzenle, durumunu değiştir.
**Ne yaptık:** (2026-12-08) Mimari: `api/types.ts` (Go JSON sözleşmesinin aynası), `api/reservations.ts` (TanStack Query hook'ları; her mutasyon `reservations`/`availability`/`guest` ağaçlarını tazeler), `lib/dates.ts` (iş günü mantıklı `today()`; saat dilimi dönüşümü sunucuda), `lib/status.ts` (etiket, renk, sunucudaki geçiş tablosunun aynası hızlı aksiyonlar), `components/ui.tsx`. `/api/me` artık `config` (saat dilimi, gün sınırı, varsayılan süre…) döndürüyor. Rotalar: `/?tarih=&ara=`, `/rezervasyon/yeni?tarih=&saat=`, `/rezervasyon/:id`, `/rezervasyon/:id/duzenle`. Gün görünümü: aktif rezervasyon + kişi özeti, iptal/biten/gelmeyenler varsayılan gizli, satırda duruma göre hızlı aksiyon (onaylı → Geldi/Gelmedi/İptal), arama tüm günlerde ve tarihe göre gruplu. Form: Ne zaman → Masa → Misafir → Notlar; masa çipleri canlı uygunluğa göre (en iyi oturan uygunlar → birleştirmelik küçükler → dolular gizli), seçili kapasite göstergesi, yetersizse gerekçe alanı, 409'da dolan masa seçimden düşer ve uygunluk tazelenir, telefon yazınca misafir geçmişi + tek dokunuşla ad doldurma, yapışkan Kaydet çubuğu. Detay sayfası Sonnet'e devredildi, gözden geçirildi. Tarayıcıda 375px'de doğrulandı: yatay taşma yok, hızlı aksiyon, 409 (başka personel masayı kaptığında), kapasite gerekçesi, 2+2 masa birleştirme, Türkçe arama ("ŞULE"→"Şule"), düzenleme. Masa çiplerine `aria-label` eklendi.

---

## F5 — SVG salon planı + masa seçimi
**Amaç:** Raporun "Excel gibi ama görsel" talebi.

- [x] `<FloorPlan>` bileşeni: `viewBox="0 0 857 542"`, masalar DB'den (`cx,cy,w,h,rotation`), kapasiteye göre sandalye çizimi, masa kodu metni
- [x] Sabit katman (`<StaticLayer>`): SAHNE, BAR, 3 kolon, mutfak/servis alanı (gri), merdiven — koordinatlar krokiden
- [x] Mod 1 — **Gün görünümü:** masa rengi = seçilen saatte dolu/boş; masaya dokun → alt panel (o masanın günlük rezervasyonları)
- [x] Mod 2 — **Seçim (form içinde):** availability renkleri (yeşil/gri/turuncu), çoklu seçim, seçili toplam kapasite göstergesi
- [x] Erişilebilirlik: masalar `tabIndex=0`, `role="button"`, `aria-label="Masa 24, 4 kişi, uygun"`, Enter/Space seçer, görünür focus
- [x] Mobil: `react-zoom-pan-pinch`, "Sığdır" butonu, pinch sırasında yanlışlıkla seçim yok, görünmez ≥44px hit alanı
- [x] Masaüstü: gün görünümünde sol plan + sağ liste split
- [x] Forma entegre: plan ↔ liste masa seçici aynı state'i paylaşır
- [x] (F4'ten devralındı) Gün görünümünde mobil Liste | Plan sekmeleri; seçim cihaz başına hatırlanır (localStorage)

**Çıkış kriteri:** Kabul kriteri #1 (PLAN §9) tarayıcıda telefon boyutunda geçiyor.
**Ne yaptık:** (2026-12-08) `components/floor-plan/`: `FloorPlan` (viewBox 857×542, `react-zoom-pan-pinch` ile pinch/zoom/pan, + / − / Sığdır düğmeleri masa olmayan mutfak köşesinde, renk = seçilen saatteki müsaitlik), `TableShape` (sandalyeler kapasiteye göre uzun kenarlara, numara dönmüş masada da dik, ≥36 birimlik görünmez dokunma alanı, `role="button"` + `aria-label` + Enter/Space + görünür odak), `StaticLayer` (SAHNE, BAR, 3 kolon, mutfak/servis bloğu — Sonnet krokiden çıkardı), `Legend`. Sürükleme/pinch sonunda masaya denk gelen tıklama `onClickCapture` ile yutulur. Gün görünümü: masaüstünde plan + liste yan yana, mobilde sekme; 15 dk'lık saat kaydırıcısı (gece yarısını geçen işletme saatlerini doğru hesaplar), masaya dokununca o günün rezervasyonları + "bu masaya rezervasyon" (`/rezervasyon/yeni?tarih=&saat=&masa=` ile ön seçimli form). Form: masa seçiminde Liste | Plan; dolu/kapalı masa planda eklenemez, sadece çıkarılabilir. Tarayıcıda doğrulandı: plan krokiyle örtüşüyor, 20:30'da dolu masalar listeyle birebir, mobilde dokunma + klavye seçimi, yakınlaştırılmış planda masa üstünden başlayan sürükleme seçim yapmıyor, normal dokunuş seçiyor, 375px'de taşma yok.

---

## F6 — Plan editörü
**Amaç:** Masa yerleri kod değişmeden düzeltilebilsin.

- [x] `/plan/duzenle`: kroki görseli (`docs/reference/salon-kroki.jpg` → `web/public/`) %30 opaklıkla arka planda, aç/kapa
- [x] Sürükle (pointer events, SVG koordinatına çevirme), seçili masada döndür (±15° butonları + serbest) ve boyut
- [x] Yan panel: kod, kapasite, şekil, grup, aktif, rezerve edilebilir, not
- [x] Yeni masa ekle / pasifleştir (silme yok — geçmiş rezervasyonlar bozulmasın)
- [x] "Kaydet" → `PUT /api/tables/layout` (tek transaction); kaydedilmemiş değişiklik uyarısı
- [x] Kod benzersizliği hatası anlaşılır gösterilir

**Çıkış kriteri:** Masa 24'ü taşı → kaydet → gün görünümü ve public plan yeni yerde gösteriyor (Kabul #8).
**Ne yaptık:** (2026-12-08) Backend (Sonnet yazdı, gözden geçirildi): `PUT /api/tables/layout` — gönderilen masaları tek `WriteTx` içinde günceller/ekler (id ≤ 0 = yeni), silme yok; doğrulama son durum üzerinden (benzersiz kod, kapasite 1–30, şekil, boyut 8–200, plan sınırları, açı (-180,180]'e normalize), hatalar `tables.<i>.<alan>` anahtarlı 422; kod takası için önce geçici kod adımı; aynı id iki kez gönderilirse hata; 9 test. Frontend: `/plan/duzenle` (üst barda "Plan düzenle"), kroki saydamlık kaydırıcısıyla arkada, sürükle-bırak (tutma noktası korunur), ok tuşları 1/10 birim, R/Shift+R ±15°, yan panelde tüm alanlar, "+ Masa ekle", "Geri al", yalnız değişen masalar gönderilir, sunucu hataları ilgili masaya eşlenir ve masa planda vurgulanır, kaydedilmemiş değişiklikte hem uygulama içi gezinme (`useBlocker`) hem sekme kapatma uyarısı. Tarayıcıda doğrulandı: kroki seed koordinatlarıyla örtüşüyor; masa 24 sürüklenip döndürüldü → kaydet → gün görünümü planında yeni yerinde (kabul #8); çakışan kod hatası doğru masada; uyarıda "hayır" editörde tutar, "evet" çıkar ve DB değişmez. Editör masaüstü/tablet odaklı (pan/zoom yok, sürüklemeyle çakışmasın diye).

---

## F7 — Paylaşım linkleri + public salon planı
**Amaç:** "Müşteriye gönderelim" ihtiyacı, minimum veriyle.

- [x] `internal/share`: 32 byte `crypto/rand` → base64url; DB'ye yalnız SHA-256
- [x] `POST /api/reservations/{id}/share` (eski aktif token'ı revoke eder, yenisini döner), `DELETE` (revoke)
- [x] Detay sayfasında: "Link oluştur / Yenile / Kopyala / WhatsApp ile gönder (`https://wa.me/<tel>?text=...`)"
- [x] `GET /api/public/r/{token}`: yalnız mekan adı, "Ahmet Y.", tarih, saat, kişi, masa kodu, durum, public_note. **İç not, telefon, ID, kullanıcı yok.** Geçersiz/iptal → 404 (genel mesaj)
- [x] `/r/:token` sayfası: özet + salon planında yalnız kendi masası vurgulu (diğer masalarda doluluk bilgisi yok)
- [x] `/salon` + `GET /api/public/floor-plan`: yerleşim + masa no + kapasite, doluluk yok
- [x] `noindex,nofollow,noarchive` meta + `X-Robots-Tag` header, `Referrer-Policy: no-referrer`
- [x] Public uçlarda IP başına rate limit; `last_accessed_at` güncelle
- [x] Testler: token çalışır; revoke/yenileme sonrası eski 404; yanıt JSON'unda `internal_note`/`phone` alanı **yok**; DB'de düz token yok

**Çıkış kriteri:** Kabul #6 ve #7 testlerle kanıtlı.
**Ne yaptık:** (2026-12-08) Güvenlik sözleşmesi Opus'ta, backend uygulaması Sonnet'te, inceleme Opus'ta. Personel: `POST|DELETE|GET /api/reservations/{id}/share` (yeni link eskisini tek transaction'da iptal eder; düz link yalnız oluşturma yanıtında döner, DB'de SHA-256). Public: `GET /api/public/r/{token}` — 43 karakter base64url biçim kontrolü, geçersiz/iptal/süresi dolmuş (ziyaretten 30 gün sonra) için aynı 404, yanıtta yalnız 9 alan (mekan, "Ahmet Y." biçiminde kısaltılmış ad, tarih, saat, bitiş, kişi, durum, müşteri notu, masa kodu+kapasite), `last_accessed_at` en fazla dakikada bir yazılır; `GET /api/public/floor-plan` yalnız aktif masa geometrisi, doluluk yok. Public uçlarda IP başına limit (30 + 2 sn'de bir), `X-Robots-Tag: noindex…`, `Referrer-Policy: no-referrer`; SPA `/r/*` de noindex. İncelemede bulunan sızıntı düzeltildi: istek logları `/r/<token>` yolunu yazıyordu → `redactPath` ile `[gizli]`. Arayüz: detay sayfasında "Müşteriyle paylaş" (Kopyala, WhatsApp mesajı hazır, telefonun paylaş menüsü, yenile/iptal, son açılma zamanı); `/r/:token` müşteri sayfası (misafire uygun durum metinleri, masası planda vurgulu, diğer masalar soluk ve doluluksuz); `/salon` genel plan + kapasite özeti. Doğrulama: testler + curl (oturumsuz) + tarayıcı 375px — yalnız izinli alanlar, düz token ne DB'de ne logda, yenileme sonrası eski link 404, iptal sonrası 404 (kabul #6), public plan doluluk göstermiyor (kabul #7). Not: bu fazda aynı klasörde başka bir oturum paralel bir F7 denemesi yazmıştı (`internal/share`, `booking/share.go`); Sonnet onu spesifikasyona uymadığı için kaldırdı, kullanılmayan tipleri temizlendi.

---

## F9 — Arayüz yeniden tasarımı
**Amaç:** Teknolojiye uzak bir personelin de tek elle, eğitimsiz kullanabileceği sade, şık, mobil öncelikli arayüz. (Kullanıcı geri bildirimi: "tasarım çok zayıf, mobil öncelik demiştik".)

- [x] Tasarım sistemi: İznik mavisi (basılabilir her şey), turkuaz = boş/geldi, safran = karar bekliyor, nar = iptal; nötr açık gri zemin; Bricolage Grotesque (saatler, başlıklar) + sistem yazısı; tüm dokunma alanları ≥ 48 px
- [x] Alt menü (başparmak bölgesi): Liste · büyük + · Salon; masaüstünde üstte
- [x] Hafta şeridi ile gün değiştirme, "Bugün/Yarın" başlığı, arama ve seyrek işler için menü (masa düzeni, salon linki, çıkış)
- [x] Zaman çizelgesi: dev saat rakamları, "Şimdi" çizgisi, satırda tek bağlamsal düğme (Onayla / Geldi / Kalktı); "Geldi" yalnız rezervasyona 1 saat kala görünür
- [x] Satıra dokununca alttan açılan rezervasyon kartı (sayfa değişmez): bilgiler, "Ara", ana işlem, Değiştir / Gelmedi / İptal, misafire WhatsApp ile link, geçmiş
- [x] Tarayıcının onay pencereleri yerine uygulama içi onay kartı ve kısa bildirimler ("Şule Işık geldi")
- [x] Yeni rezervasyon sihirbazı: Kaç kişi → Ne zaman → Hangi masa → Kimin adına → Özet; sayıya/saate dokununca kendiliğinden ilerler, en uygun masa otomatik önerilir, tanıdık misafirin adı telefondan doldurulur; değiştirme özetten başlar
- [x] Salon görünümü, giriş ekranı, misafir sayfaları ve masa düzenleyici yeni stile taşındı (son üçü Sonnet)
- [x] Duman testi yeni akışa göre yeniden yazıldı ve geçiyor

**Ne yaptık:** (2026-12-08) Telefonla gelen bir rezervasyon yaklaşık 7 dokunuşla alınıyor (4 → Yarın → 20:00 → Devam → telefon → Devam → Kaydet). 375 px'de taşma yok; masaüstünde liste ve salon yan yana. Görsel incelemede düzeltilenler: geleceğe dönük misafirlerde "Geldi" kalabalığı, kartta tek kalan düğme, gün çiplerinin kenara yapışması, masa listesinin küçükten başlaması, "gelmiş" ifadesi; duman testinin yakaladığı hata: önerilen masa bırakılınca kendiliğinden geri seçiliyordu.

---

## F10 — Organizasyon odaklı yeniden yapılanma
**Amaç:** Uygulamayı saat aralıklı restoran rezervasyonundan, özel organizasyonlara (yılbaşı programı gibi) yönelik minimal, masa planlı bir uygulamaya dönüştürmek.

- [x] Şema: `events` tablosu; rezervasyonlar bir organizasyona bağlı; `reservation_tables(event_id, table_id) WHERE active = 1` üzerinde kısmi UNIQUE index — aynı organizasyonda bir masaya ikinci aktif kayıt veritabanı seviyesinde reddedilir
- [x] Durumlar: Opsiyon (kapora bekliyor) → Kesin; Opsiyon veya Kesin → İptal (kesin son); iptal edilen kayıt masayı boşaltır
- [x] Yeni API: `GET/POST /events`, `GET/PUT/DELETE /events/{id}` (kaydı olan organizasyon silinmez → 409 `event_not_empty`), `POST /events/{id}/reservations`, `GET/PUT /reservations/{id}`, `POST /reservations/{id}/status`, paylaşım uçları, `GET /tables`, `PUT /tables/layout`, public `GET /public/r/{token}` ve `GET /public/floor-plan`
- [x] Kaldırıldı: saat ve süre, buffer, açılış/kapanış saatleri (`APP_OPEN_HOUR`, `APP_CLOSE_HOUR`, `APP_DEFAULT_DURATION_MIN`, `APP_BUFFER_MIN`), gün görünümü, hafta şeridi, saat kaydırıcısı, misafir geçmişi, durum geçmişi, sunucu tarafı arama
- [x] Organizasyon listesi (`/`): yaklaşanlar önce, geçmişler daraltılmış; oluştur / düzenle / sil sayfası
- [x] Organizasyon ekranı (`/o/:id`): "x / 55 masa dolu" özeti, misafir ve Opsiyon/Kesin sayıları
- [x] Liste sekmesi: masa numarasına göre sıralı; ad/telefon/masa araması; Tümü / Opsiyon / Kesin / İptal filtresi; opsiyon satırlarında "Kesinleştir"
- [x] Salon sekmesi: boş masa turkuaz, opsiyon safran, kesin gri çizgili; dolu masaya dokununca kayıt kartı, boş masaya dokununca "Bu masaya kayıt ekle"
- [x] 4 adımlı sihirbaz: Kaç kişi → Hangi masa (en uygun masa önceden seçili) → Kimin adına → Özet (Kapora alındı, kesin kayıt onayı, notlar)
- [x] Misafir paylaşım sayfası organizasyon adını ve tarihini gösterir; link, organizasyon tarihinden 30 gün sonra sona erer
- [x] Testler yeniden yazıldı; 20 goroutine eşzamanlılık testi: aynı organizasyonda aynı masaya 1 başarı, 19 × 409

**Ne yaptık:** (2026-12-08) Şema (`events`, veritabanı seviyesinde tek aktif kayıt kuralı), durum makinesi (Opsiyon/Kesin/İptal), yeni API ve iş kuralları, organizasyon listesi ve detay ekranları, 4 adımlı sihirbaz, misafir sayfası ve testler yeniden yazıldı; saat, süre ve gün görünümü kaldırıldı. Opus: şema, kurallar, organizasyon ekranı ve sihirbaz; Sonnet: testler, organizasyon listesi, misafir sayfası; Haiku: belgeler.

---

## F8 — Canlıya alma, yedek, son kontrol
**Amaç:** Gerçek işletmede, HTTPS üzerinde, yedekli çalışsın.

Hazırlık (bu bilgisayarda ve Linux test konteynerinde tamamlandı):
- [x] `make release`: `GOOS=linux` amd64 / arm64 tek binary (saat dilimi veritabanı içine gömülü)
- [x] `deploy/rezervasyon.service` (Restart=always, kısıtlı yetkiler), `install.sh` (kullanıcı, klasörler, env, 55 masa)
- [x] Güvenlik header'ları: `X-Content-Type-Options`, `frame-ancestors 'none'` uygulamada; HSTS `deploy/Caddyfile`'da
- [x] `app backup` (`VACUUM INTO`, doğrulamalı, rotasyonlu) + günlük 04:00 systemd timer (cron yerine), 14 yedek
- [x] Geri yükleme provası (Linux konteynerinde): bozuk yedek reddedildi, sağlam yedek yüklendi, veriler yedek anına döndü
- [x] Güncelleme betiği: yedek → binary değiştir → yeniden başlat (migration açılışta) → `/healthz`; açılmazsa eski sürüme dönüş
- [x] Playwright duman testi (`make e2e`, 375px): giriş → planda masa seçip rezervasyon → plan → paylaşım linki → müşteri sayfası

Gerçek sunucu ve işletme gerektirenler:
- [ ] VPS + alan adı; `deploy/deploy.sh kullanici@sunucu` ile kurulum (betiğin SSH kısmı henüz denenmedi)
- [ ] Caddy kurulumu ve HTTPS (`Caddyfile` henüz gerçek Caddy ile denenmedi)
- [ ] Sunucu dışı şifreli yedek (`rclone crypt` hedefi + `REZ_OFFSITE_REMOTE`)
- [ ] Gerçek sunucuda bir geri yükleme provası
- [ ] Gerçek kullanıcıları ekle (`sudo rez user add`)
- [ ] Masa planını işletmeyle editörde doğrula (PLAN §7 soruları)
- [ ] Gerçek telefonda iki parmakla yakınlaştırma denemesi

### Kabul kriterleri (PLAN §9) — 9/11
- [x] 1 Organizasyonda planda uygun masaya dokunup kayıt ekleme
- [x] 2 Aynı organizasyonda aynı masaya ikinci aktif kayıt 409; başka organizasyonda serbest
- [x] 3 Eşzamanlı isteklerden tam biri başarılı
- [x] 4 İptal edilen kayıt masayı boşaltır
- [x] 5 Çoklu masa + kapasite gerekçesi
- [x] 6 Paylaşım linki: az veri, DB'de düz token yok, yenileyince eski 404
- [x] 7 Public planda isim/doluluk yok
- [x] 8 Editörde taşınan masa her yerde yeni yerinde
- [ ] 9 375px taşma yok, kaydırma ve liste alternatifi doğrulandı; **pinch-zoom gerçek cihazda denenmedi**
- [x] 10 (kaldırıldı — artık saat yok)
- [ ] 11 HTTPS üzerinde canlı + günlük yedek + gerçek sunucuda geri yükleme

**Çıkış kriteri:** İşletme bir akşam servisini sistemle yönetti.
**Ne yaptık:** (2026-12-08) Yedek komutu (`internal/db/backup.go`, 4 test), `deploy/` (servis, zamanlayıcı, Caddyfile, install/update/restore/deploy betikleri, `rez` yönetim komutu), [DEPLOY.md](DEPLOY.md), README, mobil duman testi. Debian + systemd konteynerinde denendi: iki adımlı ilk kurulum, yalnız 127.0.0.1'de dinleme, üretimde Secure cookie, yedek servisi ve 04:00 zamanlayıcı, sistem saat dilimi dosyaları olmadan açılış, geri yükleme, güncelleme, bozuk sürümden geri dönüş. Faz, gerçek sunucu adımları bitene kadar açık.

---

## Sonraki faz adayları (MVP sonrası, öncelik sırasıyla)
1. Haftalık görünüm / saat çizelgesi (timeline)
2. Masa bloklama (`table_blocks`: tadilat, özel etkinlik)
3. İzinli masa birleştirme kombinasyonları + otomatik öneri
4. WhatsApp/SMS hatırlatma
5. No-show istatistikleri, müşteri notları
6. Bekleme listesi

# Rezervasyon — çalışma kuralları

- Kilitli kararlar: `docs/PLAN.md`. Yığın: Go stdlib `net/http` + SQLite (`modernc.org/sqlite`) + sqlc · Vite/React 19/TS/Tailwind 4 SPA, `go:embed` ile tek binary. Framework, ORM, Redis, rol sistemi ekleme.
- İlerleme: `docs/ROADMAP.md`. Sırayla faz faz ilerle; madde bitince `[x]` yap, faz sonunda "Ne yaptık" satırını doldur ve genel durum tablosunu güncelle.
- Herkes admin; yetki/rol kodu yazma.
- Uygulama organizasyon (event) odaklıdır: saat/süre yok, masa organizasyon boyunca ayrılır. Kayıt yazmaları tek bağlantılı write pool'da `BEGIN IMMEDIATE` içinde; aynı organizasyonda bir masa için tek aktif kayıt kuralını ayrıca `reservation_tables` üzerindeki kısmi UNIQUE index garanti eder.
- Tarihler `YYYY-MM-DD` metin; zaman damgaları UTC unix saniye; arayüzde Europe/Istanbul.
- Public uçlar (`/api/public/*`) iç not, telefon, iç ID döndürmez.
- Masa seed'i: `internal/seed/masalar.csv` (binary içine gömülü) (viewBox 0 0 857 542, krokiyle 1:1).
- Arayüz metinleri Türkçe.
- sqlc: `sqlc.slice` her zaman tüm `sqlc.arg`'lardan SONRA gelmeli (yoksa numaralı parametreler kayar); `.sql` yorumlarında `?` kullanma (sqlc ayrıştırıcısını bozar). `make sqlc` çıktısını gizleme.

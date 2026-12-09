# Yol haritası

Kararlar: [PLAN.md](PLAN.md). Biten madde `[x]` yapılır; faz bitince "Ne yaptık" yazılır ve tablo güncellenir.

## Genel durum

| Faz | Konu | Durum |
|---|---|---|
| 1 | Temel: sunucu, veritabanı, oturum, komutlar | ✅ |
| 2 | Organizasyon ve kayıt akışı | ✅ |
| 3 | Salon planı, düzenleyici, misafir linki | ✅ |
| 4 | Canlıya alma ve son kontroller | 🟨 demo yayında |

## 1. Temel

- [x] Tek binary: API, gömülü arayüz, sağlık kontrolü
- [x] SQLite, migration, 56 masalık başlangıç verisi
- [x] Giriş, oturum, CSRF koruması, hız sınırı

**Ne yaptık:** Yönetim komutlarıyla (`seed`, `user`, `backup`) birlikte çalışan temel uygulama.

## 2. Organizasyon ve kayıt

- [x] Organizasyon listesi ve ekranı (liste, arama, filtre)
- [x] 4 adımlı kayıt: kişi sayısı, masa, misafir, özet
- [x] Opsiyon, Kesin, İptal durumları
- [x] Aynı masaya çift kayıt engeli (eşzamanlılık testiyle)

**Ne yaptık:** Mobil öncelikli, tek elle kullanılabilen kayıt akışı.

## 3. Salon planı ve paylaşım

- [x] Yakınlaştırılabilir salon planı, masadan kayıt
- [x] Masa düzenleyici
- [x] Misafir linki ve genel salon planı
- [x] Yeni giriş ekranı
- [x] Kullanıcı yönetimi ve şifre değiştirme sayfaları
- [x] Müsait masalar görseli: salon görünümünden tek dokunuşla müşteriye gidecek PNG ve açıklama
- [x] Müşteri salon linki organizasyona özel: müsait ve dolu masalar ayrı görünür (`/salon/KOD`)

**Ne yaptık:** Liste ve plan aynı veriyi gösteriyor; misafir yalnız kendi kaydını görüyor.

## 4. Canlıya alma

- [x] Kurulum, güncelleme ve geri yükleme betikleri
- [x] Günlük yedek
- [x] Mobil duman testi (`make e2e`)
- [x] Demo sunucusuna kurulum ve HTTPS
- [ ] Müşteri alan adı; proxy ile sunucu arasında da TLS
- [ ] Sunucu dışı şifreli yedek
- [ ] Gerçek sunucuda geri yükleme provası
- [ ] Gerçek kullanıcılar ve güçlü parolalar
- [ ] Masa planının işletmeyle doğrulanması
- [ ] Gerçek telefonda iki parmakla yakınlaştırma denemesi

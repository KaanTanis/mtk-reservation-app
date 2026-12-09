# Canlıya alma ve işletim

Küçük bir Linux sunucu (Debian/Ubuntu, systemd) yeterli. Veritabanı yerel diskte durmalı.

Aşağıdaki `kullanici@sunucu` ve `rez.example.com` yerine kendi değerlerinizi yazın. Gerçek sunucu adresi ve parolalar repoya yazılmaz.

## İlk kurulum

Hazırlık: alan adı sunucuya yönlensin; yalnız 22, 80, 443 açık olsun; sunucuda `curl` ve bir ters proxy (Caddy veya nginx) bulunsun.

Bu bilgisayardan (ARM sunucuda sona `arm64` ekleyin):

```bash
deploy/deploy.sh kullanici@sunucu
```

İlk çalıştırma `/etc/rezervasyon.env` dosyasını oluşturup durur. Sunucuda alan adını ve mekan adını yazın:

```bash
sudo nano /etc/rezervasyon.env
```

`deploy/deploy.sh` komutunu tekrar çalıştırın, sonra kullanıcı ekleyin (parola gizli sorulur):

```bash
sudo rez user add --email kisi@ornek.com --name "Ad Soyad"
```

Sonraki kullanıcıları uygulamada menüden **Kullanıcılar** sayfasından ekleyebilirsiniz; şifreyi herkes **Şifremi değiştir** sayfasından değiştirir.

## Ters proxy

Uygulama yalnız `127.0.0.1:8080` adresini dinler. Birini seçin:

- **Caddy:** [Caddyfile](../deploy/Caddyfile) dosyasını `/etc/caddy/Caddyfile` yapın. Sertifikayı kendisi alır.
- **nginx + Cloudflare:** [nginx.conf](../deploy/nginx.conf) örneğini kullanın.

Erişim logu açmayın; misafir linkleri loga düşer.

## Güncelleme

```bash
deploy/deploy.sh kullanici@sunucu
```

Testleri çalıştırır, derler, önce yedek alır, yeni sürümü koyar. Açılmazsa eskisine döner.

Alan adı veya mekan adı değişirse `/etc/rezervasyon.env` ve proxy ayarını güncelleyip `sudo systemctl restart rezervasyon` çalıştırın.

## Sunucudaki dosyalar

| Ne | Nerede |
|---|---|
| Program | `/opt/rezervasyon/` |
| Veritabanı | `/var/lib/rezervasyon/app.db` |
| Ayarlar | `/etc/rezervasyon.env` |
| Yedekler | `/var/backups/rezervasyon/` |

## Yedek

Her gün 04:00'te alınır (son 14 tane); her güncellemeden önce de bir tane (son 5). Elle almak için:

```bash
sudo systemctl start rezervasyon-backup
```

**Sunucu dışı kopya:** `rclone` ile şifreli (`crypt`) bir hedef tanımlayın:

```bash
sudo rclone config --config /etc/rezervasyon-rclone.conf
```

```bash
sudo chown root:rezervasyon /etc/rezervasyon-rclone.conf
```

```bash
sudo chmod 640 /etc/rezervasyon-rclone.conf
```

`/etc/rezervasyon.env` içine `REZ_OFFSITE_REMOTE=hedefadi:` yazın. Uzak kopyalar otomatik silinmez.

## Geri yükleme

```bash
sudo /opt/rezervasyon/restore.sh /var/backups/rezervasyon/rez-YYYYMMDD-HHMMSS.db
```

Yedeği doğrular; mevcut veritabanını silmez, `onceki-*` klasörüne taşır.

## Sorun giderme

| Belirti | Bakın |
|---|---|
| Site açılmıyor | `systemctl status rezervasyon` ve proxy |
| Hata veriyor | `journalctl -u rezervasyon -n 100` |
| Giriş yapılamıyor | `sudo rez user list`, `sudo rez user passwd --email ...` |
| Misafir linki yanlış adreste | `APP_BASE_URL` |

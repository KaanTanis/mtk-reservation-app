# Canlıya alma ve işletim

Sunucu: küçük bir Linux VPS (Debian/Ubuntu, systemd). Veritabanı **yerel diskte** durmalı (ağ diski olmaz).

## 1. Hazırlık (bir kez)

- Bir alan adının (ör. `rez.alanadiniz.com`) A kaydı sunucunun IP adresine baksın.
- Güvenlik duvarında yalnız 22, 80, 443 açık olsun.
- Sunucuda `curl` ve [Caddy](https://caddyserver.com/docs/install) kurulu olsun.
- Sunucuda `sudo` yetkili bir kullanıcıyla SSH erişiminiz olsun.

## 2. İlk kurulum

Bu bilgisayardan (sunucu ARM ise sona `arm64` ekleyin):

```bash
deploy/deploy.sh kullanici@sunucu
```

İlk çalıştırma `/etc/rezervasyon.env` dosyasını oluşturup durur. Sunucuda alan adını ve mekan adını yazın:

```bash
sudo nano /etc/rezervasyon.env
```

Sonra aynı `deploy/deploy.sh` komutunu tekrar çalıştırın. Bu kez 55 masa yüklenir, servis ve günlük yedek açılır.

Caddy ayarı: [deploy/Caddyfile](../deploy/Caddyfile) dosyasındaki alan adını değiştirip `/etc/caddy/Caddyfile` yerine koyun, ardından:

```bash
sudo systemctl reload caddy
```

Kullanıcıları ekleyin (şifreyi terminalde gizli sorar):

```bash
sudo rez user add --email kisi@ornek.com --name "Ad Soyad"
```

## 3. Güncelleme

Aynı komut:

```bash
deploy/deploy.sh kullanici@sunucu
```

Testleri çalıştırır, derler, **önce yedek alır**, yeni sürümü koyar, sağlık kontrolü yapar. Yeni sürüm açılmazsa eskisine döner.

## 4. Yedekler

- Her gün 04:00 (İstanbul): `/var/backups/rezervasyon/rez-*.db`, son 14 tanesi saklanır.
- Her güncellemeden önce: `guncelleme-*.db`, son 5 tanesi saklanır.
- Elle yedek: `sudo systemctl start rezervasyon-backup`
- Durum: `systemctl list-timers rezervasyon-backup.timer` ve `journalctl -u rezervasyon-backup`

### Sunucu dışı kopya (canlıya çıkmadan kurun)

Sunucu giderse yerel yedek de gider. `rclone` kurup **crypt** tipinde (şifreli) bir hedef tanımlayın:

```bash
sudo rclone config --config /etc/rezervasyon-rclone.conf
```

```bash
sudo chown root:rezervasyon /etc/rezervasyon-rclone.conf
```

```bash
sudo chmod 640 /etc/rezervasyon-rclone.conf
```

Sonra `/etc/rezervasyon.env` içine `REZ_OFFSITE_REMOTE=hedefadi:` yazın ve `sudo systemctl start rezervasyon-backup` ile deneyin.
Uzak kopyalar otomatik silinmez; saklama süresini (KVKK) depolama tarafında ayarlayın.

## 5. Geri yükleme

```bash
sudo /opt/rezervasyon/restore.sh /var/backups/rezervasyon/rez-YYYYMMDD-HHMMSS.db
```

Yedeği önce doğrular. Mevcut veritabanını silmez, `/var/lib/rezervasyon/onceki-*` klasörüne taşır (içinde işiniz bitince elle silin).

## 6. Sorun giderme

| Belirti | Bakılacak yer |
|---|---|
| Site açılmıyor | `systemctl status rezervasyon caddy` |
| Hata veriyor | `journalctl -u rezervasyon -n 100` |
| Giriş yapılamıyor | `sudo rez user list`; şifre için `sudo rez user passwd --email ...` |
| Paylaşım linki yanlış adrese gidiyor | `APP_BASE_URL` |

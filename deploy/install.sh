#!/bin/sh
# Sunucuda root olarak çalışır; yanında "app" binary'si ve deploy/ dosyaları olmalı.
# İlk kurulumda da güncellemede de aynı komut: sudo sh install.sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)

[ "$(id -u)" = 0 ] || { echo "root gerekli: sudo sh install.sh" >&2; exit 1; }
[ -f "$here/app" ] || { echo "app binary'si bu klasörde yok" >&2; exit 1; }
command -v curl >/dev/null || { echo "curl kurulu değil" >&2; exit 1; }
chmod +x "$here/app"
"$here/app" help >/dev/null || { echo "binary bu sunucuda çalışmıyor (mimari yanlış olabilir)" >&2; exit 1; }

id rezervasyon >/dev/null 2>&1 ||
	useradd --system --user-group --home-dir /var/lib/rezervasyon --shell /usr/sbin/nologin rezervasyon
install -d -m 755 /opt/rezervasyon
install -d -o rezervasyon -g rezervasyon -m 700 /var/lib/rezervasyon /var/backups/rezervasyon
[ -f /etc/rezervasyon.env ] ||
	install -o root -g rezervasyon -m 640 "$here/rezervasyon.env.example" /etc/rezervasyon.env

install -m 755 "$here/offsite.sh" /opt/rezervasyon/offsite.sh
install -m 644 "$here/health.sh" /opt/rezervasyon/health.sh
install -m 755 "$here/update.sh" /opt/rezervasyon/update.sh
install -m 755 "$here/restore.sh" /opt/rezervasyon/restore.sh
install -m 755 "$here/rez" /usr/local/bin/rez
install -m 644 "$here/rezervasyon.service" "$here/rezervasyon-backup.service" \
	"$here/rezervasyon-backup.timer" /etc/systemd/system/
systemctl daemon-reload

if [ -x /opt/rezervasyon/app ]; then
	exec /opt/rezervasyon/update.sh "$here/app"
fi

if grep -q 'rez\.example\.com' /etc/rezervasyon.env; then
	echo
	echo "İlk kurulum: önce /etc/rezervasyon.env içinde alan adını ve mekan adını yazın,"
	echo "sonra aynı komutu tekrar çalıştırın."
	exit 0
fi

install -m 755 "$here/app" /opt/rezervasyon/app
rez seed tables
systemctl enable --now rezervasyon rezervasyon-backup.timer

. /etc/rezervasyon.env
. /opt/rezervasyon/health.sh
wait_healthy || { echo "sunucu ayağa kalkmadı: journalctl -u rezervasyon" >&2; exit 1; }
echo
echo "Kurulum tamam. Sırada:"
echo "  sudo rez user add --email kisi@ornek.com --name \"Ad Soyad\""
echo "  Caddy kurup deploy/Caddyfile'ı /etc/caddy/Caddyfile olarak kullanın."

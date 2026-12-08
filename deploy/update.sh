#!/bin/sh
# Çalışan kurulumu günceller: yedek al → binary değiştir → yeniden başlat → kontrol et.
# Kullanım: sudo /opt/rezervasyon/update.sh /yol/yeni-app
set -eu
new=$1
set -a
. /etc/rezervasyon.env
set +a
. /opt/rezervasyon/health.sh

backup=/var/backups/rezervasyon/guncelleme-$(date +%Y%m%d-%H%M%S).db
rez backup --out "$backup"
# Güncelleme yedeklerinden yalnız son 5'i kalsın (kişisel veri birikmesin).
ls -1 /var/backups/rezervasyon/guncelleme-*.db | head -n -5 | xargs -r rm --

cp -p /opt/rezervasyon/app /opt/rezervasyon/app.onceki
install -m 755 "$new" /opt/rezervasyon/app.yeni
mv /opt/rezervasyon/app.yeni /opt/rezervasyon/app
systemctl restart rezervasyon # açılışta migration uygulanır

if wait_healthy; then
	systemctl enable --now rezervasyon-backup.timer
	echo "güncellendi. Güncelleme öncesi yedek: $backup"
	exit 0
fi

echo "yeni sürüm ayağa kalkmadı, eski sürüme dönülüyor" >&2
journalctl -u rezervasyon -n 20 --no-pager >&2 || true
mv /opt/rezervasyon/app.onceki /opt/rezervasyon/app
systemctl reset-failed rezervasyon || true
systemctl restart rezervasyon
if wait_healthy; then
	echo "eski sürüm çalışıyor." >&2
else
	echo "eski sürüm de açılmadı (şema değişmiş olabilir). Yedeği geri yükleyin:" >&2
	echo "  sudo /opt/rezervasyon/restore.sh $backup" >&2
fi
exit 1

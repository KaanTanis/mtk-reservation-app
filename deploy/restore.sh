#!/bin/sh
# Bir yedeği geri yükler. Mevcut veritabanı silinmez, kenara taşınır.
# Kullanım: sudo /opt/rezervasyon/restore.sh /var/backups/rezervasyon/rez-....db
set -eu
file=${1:?kullanım: restore.sh YEDEK_DOSYASI}
[ "$(id -u)" = 0 ] || { echo "root gerekli" >&2; exit 1; }
[ -f "$file" ] || { echo "dosya yok: $file" >&2; exit 1; }
set -a
. /etc/rezervasyon.env
set +a
. /opt/rezervasyon/health.sh

/opt/rezervasyon/app backup --verify "$file" # bozuk yedekle hiçbir şeye dokunma

systemctl stop rezervasyon
aside=$(dirname "$APP_DB_PATH")/onceki-$(date +%Y%m%d-%H%M%S)
install -d -o rezervasyon -g rezervasyon -m 700 "$aside"
# -wal ve -shm de taşınmalı: eski WAL yeni dosyaya uygulanırsa veritabanı bozulur.
for f in "$APP_DB_PATH" "$APP_DB_PATH-wal" "$APP_DB_PATH-shm"; do
	if [ -e "$f" ]; then mv "$f" "$aside/"; fi
done
install -o rezervasyon -g rezervasyon -m 600 "$file" "$APP_DB_PATH"
systemctl start rezervasyon
wait_healthy || { echo "sunucu açılmadı: journalctl -u rezervasyon" >&2; exit 1; }
echo "geri yüklendi. Önceki veritabanı: $aside"

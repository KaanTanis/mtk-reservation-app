#!/bin/sh
# Yedekleri sunucu dışına kopyalar. REZ_OFFSITE_REMOTE boşsa hiçbir şey yapmaz.
set -eu
if [ -z "${REZ_OFFSITE_REMOTE:-}" ]; then
	echo "UYARI: sunucu dışı yedek ayarlanmamış (REZ_OFFSITE_REMOTE boş)"
	exit 0
fi
command -v rclone >/dev/null || { echo "rclone kurulu değil" >&2; exit 1; }
rclone copy /var/backups/rezervasyon "$REZ_OFFSITE_REMOTE" --include 'rez-*.db' --include 'guncelleme-*.db'
echo "sunucu dışına kopyalandı: $REZ_OFFSITE_REMOTE"

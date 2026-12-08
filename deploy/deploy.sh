#!/bin/sh
# Bu bilgisayardan sunucuya kurulum/güncelleme.
# Kullanım: deploy/deploy.sh kullanici@sunucu [amd64|arm64]
set -eu
host=${1:?kullanım: deploy/deploy.sh kullanici@sunucu [amd64|arm64]}
arch=${2:-amd64}
root=$(cd "$(dirname "$0")/.." && pwd)

make -C "$root" test
make -C "$root" release ARCH="$arch"

tmp=$(ssh "$host" mktemp -d)
cd "$root/deploy"
scp rezervasyon.env.example rezervasyon.service rezervasyon-backup.service rezervasyon-backup.timer \
	rez offsite.sh health.sh install.sh update.sh restore.sh "$host:$tmp/"
scp "$root/bin/app-linux-$arch" "$host:$tmp/app"
ssh -t "$host" "sudo sh $tmp/install.sh; status=\$?; rm -r $tmp; exit \$status"

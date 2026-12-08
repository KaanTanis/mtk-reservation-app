#!/bin/sh
# Duman testi için: geçici veritabanı + test kullanıcısı ile sunucu. Önce `make build`.
set -eu
dir=$(mktemp -d)
export APP_DB_PATH="$dir/app.db" APP_ADDR=127.0.0.1:8099 APP_BASE_URL=http://127.0.0.1:8099
export APP_VENUE_NAME="E2E Restoran"
app="$(dirname "$0")/../../bin/app"
"$app" seed tables
printf 'e2e-test-sifresi\n' | "$app" user add --email e2e@ornek.test --name "E2E Kullanici"
exec "$app" serve

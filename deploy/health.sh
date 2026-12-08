# Ortak sağlık kontrolü; diğer betikler "." ile içeri alır. /etc/rezervasyon.env yüklü olmalı.
wait_healthy() {
	i=0
	while [ "$i" -lt 20 ]; do
		if curl -fsS "http://${APP_ADDR}/healthz" >/dev/null 2>&1; then
			return 0
		fi
		i=$((i + 1))
		sleep 1
	done
	return 1
}

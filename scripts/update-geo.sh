#!/usr/bin/env bash
# Обновление локального индекса геокодера GeoNames (раз в месяц).
#
# Скачивает cities1000.zip, admin1CodesASCII.txt, countryInfo.txt и
# alternateNamesV2.zip, собирает geo/cities.idx v2 (с русскими именами, регионом
# и страной), атомарно подменяет файл у astro-core и перезапускает сервис
# (индекс читается один раз при старте).
# Лог — ~/.local/state/astro3d-geo/, при ошибке — сообщение в Telegram.
set -uo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
a3d_timer_report() { :; }
ROOT="${A3D_GEO_ROOT:-$REPO_DIR}"
APP_ROOT="${A3D_STAND_ROOT:-$(cd "$ROOT/../.." && pwd)}"
SITE_DIR="${A3D_SITE_ROOT:-$APP_ROOT/astro3d.ru}"
INDEX="${A3D_GEO_INDEX:-$APP_ROOT/data/geo/cities.idx}"
if [ -r "$SITE_DIR/scripts/lib/timer-report.sh" ]; then
  . "$SITE_DIR/scripts/lib/timer-report.sh"
  A3D_TIMER_ID=geo_update
fi
STATE_DIR="${HOME}/.local/state/astro3d-geo"
mkdir -p "$STATE_DIR"
LOG="$STATE_DIR/update-$(date +%Y%m%d).log"

exec >>"$LOG" 2>&1
echo "=== $(date -Is) обновление индекса GeoNames"

# /tmp на проде — tmpfs (мало места), 200 МБ alternateNamesV2 качаем в кэш на диске.
mkdir -p "${HOME}/.cache"
TMP="$(mktemp -d "${HOME}/.cache/a3d-geo-update.XXXXXX")"
trap 'rc=$?; rm -rf "$TMP"; a3d_timer_report "$rc" "${A3D_TIMER_MSG:-}"; exit "$rc"' EXIT

fail() {
  echo "ПРОВАЛ: $1"
  A3D_TIMER_MSG="обновление не удалось: $1"
  token=$(grep -m1 '^TELEGRAM_BOT_TOKEN=' $APP_ROOT/services/site-cloud/site.env 2>/dev/null | cut -d= -f2- | tr -d '"'"'"'')
  chat=$(grep -m1 '^DRILL_TG_CHAT=' $APP_ROOT/services/pb-sidecar/backup.env 2>/dev/null | cut -d= -f2- | tr -d '"'"'"'')
  if [ -n "$token" ] && [ -n "$chat" ] && [ "${A3D_ALERT_DRY:-0}" != "1" ]; then
    curl -sf -m 15 -X POST "https://api.telegram.org/bot${token}/sendMessage" \
      -d "chat_id=${chat}" --data-urlencode "text=astro3d: обновление геокодера не удалось — $1" >/dev/null || true
  fi
  exit 1
}

curl -fsS -m 300 -o "$TMP/cities1000.zip" \
  https://download.geonames.org/export/dump/cities1000.zip || fail "не скачался дамп городов"
curl -fsS -m 300 -o "$TMP/admin1CodesASCII.txt" \
  https://download.geonames.org/export/dump/admin1CodesASCII.txt || fail "не скачался список регионов"
curl -fsS -m 300 -o "$TMP/countryInfo.txt" \
  https://download.geonames.org/export/dump/countryInfo.txt || fail "не скачался список стран"
curl -fsS -m 1200 -o "$TMP/alternateNamesV2.zip" \
  https://download.geonames.org/export/dump/alternateNamesV2.zip || fail "не скачались альтернативные названия"

(cd "$ROOT" && go run ./cmd/geobuild \
  -zip "$TMP/cities1000.zip" \
  -admin1 "$TMP/admin1CodesASCII.txt" \
  -countries "$TMP/countryInfo.txt" \
  -alt "$TMP/alternateNamesV2.zip" \
  -out "$INDEX.new") \
  || fail "не собрался индекс"

size=$(stat -c %s "$INDEX.new" 2>/dev/null || echo 0)
[ "$size" -gt 20000000 ] || fail "индекс подозрительно мал ($size байт)"

mv "$INDEX.new" "$INDEX" || fail "не удалось подменить индекс"
sudo -n /usr/bin/systemctl restart astro-core.service || fail "не удалось перезапустить astro-core"

sleep 2
code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' http://127.0.0.1:8084/healthz || echo 000)
[ "$code" = "200" ] || fail "astro-core не поднялся после обновления (healthz $code)"

A3D_TIMER_MSG="индекс обновлён: $(du -h "$INDEX" | cut -f1), astro-core отвечает"
echo "готово: индекс $(du -h "$INDEX" | cut -f1), astro-core отвечает"

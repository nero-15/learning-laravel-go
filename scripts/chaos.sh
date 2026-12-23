#!/bin/sh
# 大会の途中で worker を何度も強制終了し、記録が 1 件も欠けず・重ならないことを確かめる。
#   make chaos SEED=42 KILLS=3
# `make up` で立てた環境に対して流す。5 分を 1 秒で進めるので数分で終わる。
set -eu

SEED="${SEED:-42}"
KILLS="${KILLS:-3}"
LIMIT_SECONDS=600

sql() { docker compose exec -T postgres psql -U postgres -d laravel -Atc "$1"; }

# 進行中の大会があれば、終わるまで待ってから始める。
waited=0
until docker compose exec -T -e MATCH_SEGMENT_SECONDS=1 app /srv/app/app matchday:start --seed="${SEED}" 2>/dev/null; do
    [ "$waited" -lt "$LIMIT_SECONDS" ] || { echo "前の大会が終わらない" >&2; exit 1; }
    sleep 3
    waited=$((waited + 3))
done
sleep 3
ID="$(sql 'select max(id) from tournaments')"
echo "大会 ${ID}（シード ${SEED}）を開始"

for n in $(seq 1 "${KILLS}"); do
    sleep 7
    docker compose kill -s KILL queue >/dev/null 2>&1
    echo "worker を強制終了 ${n}/${KILLS}（記録済み $(sql "select count(*) from match_events e join matches m on m.id = e.match_id where m.tournament_id = ${ID}") 件）"
    sleep 2
    docker compose up -d --no-deps queue >/dev/null 2>&1
done

waited=0
while [ "$(sql "select status from tournaments where id = ${ID}")" = live ]; do
    [ "$waited" -lt "$LIMIT_SECONDS" ] || { echo "大会が終わらない" >&2; exit 1; }
    sleep 3
    waited=$((waited + 3))
done

docker compose exec -T app /srv/app/app matchday:verify "${ID}"

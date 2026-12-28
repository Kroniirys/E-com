#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
: "${DAISY_BIN:?}" "${DATABASE_URL:?}"
[[ $POSTGRES_DB == daisy28_test && $DATABASE_URL == *@127.0.0.1:52481/daisy28_test* ]]
BASE_URL=$DATABASE_URL
container=daisy28check-postgres-1
workers=(1 2 4 2 4 1 4 1 2)
for j in "${!workers[@]}";do
 export POSTGRES_DB="mixed${j}_test"
 docker exec "$container" createdb -U ecom -T daisy_template "$POSTGRES_DB"
 export DATABASE_URL="${BASE_URL/daisy28_test/$POSTGRES_DB}"
 export BROKER_PREFIX="mixtrial$j"
 export RATE_LIMIT_PREFIX="mixtrial$j:"
 "$DAISY_BIN/api" > /dev/null 2>&1 &
 export TEST_PID=$!
 trap 'kill -TERM "$TEST_PID" 2>/dev/null || true' EXIT
 sleep 1
 python3 trial.py "$j" "${workers[$j]}"
 kill -TERM "$TEST_PID"
 wait "$TEST_PID" || true
 trap - EXIT
done

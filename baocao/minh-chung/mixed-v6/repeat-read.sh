#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
: "${DAISY_BIN:?}" "${DATABASE_URL:?}"
[[ $POSTGRES_DB == daisy28_test && $DATABASE_URL == *@127.0.0.1:52481/daisy28_test* ]]
BASE_URL=$DATABASE_URL
container=daisy28check-postgres-1
rates=(50 50 250 250 750 750 250 250 750 750 50 50 750 750 50 50 250 250)
modes=(false true false true false true true false true false true false false true false true false true)
for j in "${!rates[@]}";do
 export POSTGRES_DB="read${j}_test"
 docker exec "$container" createdb -U ecom -T daisy_template "$POSTGRES_DB"
 export DATABASE_URL="${BASE_URL/daisy28_test/$POSTGRES_DB}"
 export BROKER_PREFIX="readtrial$j"
 export RATE_LIMIT_PREFIX="readtrial$j:"
 "$DAISY_BIN/api" > /dev/null 2>&1 &
 export TEST_PID=$!
 trap 'kill -TERM "$TEST_PID" 2>/dev/null || true' EXIT
 sleep 1
 RATE="${rates[$j]}" VIEW="${modes[$j]}" python3 detail60.py "$j" 1
 kill -TERM "$TEST_PID"
 wait "$TEST_PID" || true
 trap - EXIT
done

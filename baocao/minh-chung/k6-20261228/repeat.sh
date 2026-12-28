set -eu
cd "$(dirname "$0")"
run=$(mktemp -d ./repeat-XXXXXX)
cp detail.js "$run"
cd "$run"
sql(){ docker exec daisy28check-postgres-1 psql -U ecom -d daisy28_test -Atc "$1"; }
ID=$(sql "select id from products where sku='BASE-CHAIR'")
echo "$ID" > product.txt
snap(){ sql "select clock_timestamp(),coalesce((select sum(views) from product_views where product_id='$ID'),0),count(*),count(*) filter(where published_at is null) from outbox_events where type='product.viewed' and aggregate_id='$ID'"; }
for rate in 50 250 750;do
 for view in false true;do
 name=$rate-$view
 echo "$name"
 curl -fsS "http://127.0.0.1:52485/api/v1/products/$ID" >/dev/null
 snap >$name.csv
 docker run --rm -i --network host grafana/k6:2.4.0 run --quiet -e RATE=$rate -e VIEW=$view -e ID=$ID - <detail.js >$name.json &
 pid=$!
 while kill -0 $pid 2>/dev/null; do snap >>$name.csv; sleep 1;done
 wait $pid
 snap >>$name.csv
 for i in $(seq 1 90); do
 if grep -q '|0$' <(tail -1 $name.csv);then break;fi
 sleep 1; snap >>$name.csv
 done
 tail -1 $name.csv
 docker exec daisy28check-redis-1 sh -c 'for k in $(redis-cli keys "*:views:*");do redis-cli zscore "$k" "$1";done' sh "$ID" >$name.redis
 done
done

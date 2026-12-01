package metrics

import (
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

var mu sync.Mutex
var values = map[string]float64{
	"ecom_cache_hit_total": 0, "ecom_cache_miss_total": 0, "ecom_cache_fallback_total": 0,
	"ecom_consumer_retry_total": 0, "ecom_consumer_dlq_total": 0, "ecom_consumer_success_total": 0,
	"ecom_worker_broker_connected": 0,
}

func Set(name string, value float64) { mu.Lock(); values[name] = value; mu.Unlock() }

func Add(name string, value float64) { mu.Lock(); values[name] += value; mu.Unlock() }
func HTTP(route string, status int, elapsed time.Duration) {
	route = strings.ReplaceAll(route, `"`, "")
	mu.Lock()
	defer mu.Unlock()
	values[fmt.Sprintf("ecom_http_requests_total{route=%q,status=%q}", route, fmt.Sprint(status))]++
	values[fmt.Sprintf("ecom_http_duration_seconds_sum{route=%q}", route)] += elapsed.Seconds()
	values[fmt.Sprintf("ecom_http_duration_seconds_count{route=%q}", route)]++
	for _, bound := range []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10} {
		key := fmt.Sprintf("ecom_http_duration_seconds_bucket{route=%q,le=%q}", route, fmt.Sprint(bound))
		value := float64(0)
		if elapsed.Seconds() <= bound {
			value = 1
		}
		values[key] += value
	}
	values[fmt.Sprintf(`ecom_http_duration_seconds_bucket{route=%q,le="+Inf"}`, route)]++
}
func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		var memory runtime.MemStats
		runtime.ReadMemStats(&memory)
		fmt.Fprintf(w, "ecom_go_heap_bytes %d\necom_go_goroutines %d\n", memory.HeapAlloc, runtime.NumGoroutine())
		mu.Lock()
		snapshot := make(map[string]float64, len(values))
		for key, value := range values {
			snapshot[key] = value
		}
		mu.Unlock()
		keys := make([]string, 0, len(snapshot))
		for key := range snapshot {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		fmt.Fprintln(w, "# TYPE ecom_http_requests_total counter\n# TYPE ecom_http_duration_seconds histogram")
		for _, key := range keys {
			fmt.Fprintf(w, "%s %g\n", key, snapshot[key])
		}
		pool, e := db.DB()
		if e == nil {
			stats := pool.Stats()
			fmt.Fprintf(w, "ecom_db_open_connections %d\necom_db_in_use_connections %d\n", stats.OpenConnections, stats.InUse)
		}
		var row struct {
			Pending int64
			Age     float64
		}
		if e := db.WithContext(r.Context()).Raw("SELECT count(*) AS pending, COALESCE(EXTRACT(EPOCH FROM now()-min(occurred_at)),0) AS age FROM outbox_events WHERE published_at IS NULL").Scan(&row).Error; e == nil {
			fmt.Fprintf(w, "ecom_outbox_pending %d\necom_outbox_oldest_seconds %g\n", row.Pending, row.Age)
		}
	}
}

// Package monitoring aggregates fixed, read-only health and Prometheus queries for admins.
package monitoring

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"ecommerce.local/base/internal/config"
)

const requests = `ecom_http_requests_total{job="api",route=~"/api/v1/.*",route!="/api/v1/admin/monitor"}`
const durations = `{job="api",route=~"/api/v1/.*",route!="/api/v1/admin/monitor"}`

type Query struct{ ID, Unit, Expression string }

var Queries = []Query{
	{"requests", "req/s", `sum(rate(` + requests + `[5m]))`},
	{"latency_mean", "seconds", `sum(rate(ecom_http_duration_seconds_sum` + durations + `[5m])) / sum(rate(ecom_http_duration_seconds_count` + durations + `[5m]))`},
	{"latency_p95", "seconds", `histogram_quantile(0.95, sum by(le)(rate(ecom_http_duration_seconds_bucket` + durations + `[5m])))`},
	{"errors", "percent", `100 * ((sum(rate(ecom_http_requests_total{job="api",route=~"/api/v1/.*",route!="/api/v1/admin/monitor",status=~"5.."}[5m])) or vector(0)) / sum(rate(` + requests + `[5m])))`},
	{"cache_hit", "percent", `100 * sum(rate(ecom_cache_hit_total{job="api"}[5m])) / (sum(rate(ecom_cache_hit_total{job="api"}[5m])) + sum(rate(ecom_cache_miss_total{job="api"}[5m])) + sum(rate(ecom_cache_fallback_total{job="api"}[5m])))`},
	{"db_open", "connections", `max(ecom_db_open_connections{job="api"})`},
	{"db_busy", "connections", `max(ecom_db_in_use_connections{job="api"})`},
	{"outbox", "events", `max(ecom_outbox_pending{job="api"})`},
	{"outbox_age", "seconds", `max(ecom_outbox_oldest_seconds{job="api"})`},
	{"heap", "bytes", `max(ecom_go_heap_bytes{job="api"})`},
	{"goroutines", "goroutines", `max(ecom_go_goroutines{job="api"})`},
	{"retries", "events", `max(ecom_consumer_retry_total{job="worker"})`},
	{"dlq", "events", `max(ecom_consumer_dlq_total{job="worker"})`},
	{"broker", "boolean", `max(ecom_worker_broker_connected{job="worker"})`},
}

type Point struct {
	Timestamp float64  `json:"timestamp"`
	Value     *float64 `json:"value"`
}
type Metric struct {
	ID      string   `json:"id"`
	Unit    string   `json:"unit"`
	Status  string   `json:"status"`
	Value   *float64 `json:"value"`
	History []Point  `json:"history"`
}
type Health struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Source string `json:"source"`
}
type Tool struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}
type Snapshot struct {
	Enabled        bool      `json:"enabled"`
	CollectedAt    time.Time `json:"collected_at"`
	RangeSeconds   int       `json:"range_seconds"`
	RefreshSeconds int       `json:"refresh_seconds"`
	Services       []Health  `json:"services"`
	Metrics        []Metric  `json:"metrics"`
	Tools          []Tool    `json:"tools"`
	Warnings       []string  `json:"warnings"`
}
type Service struct {
	Config                    config.Monitoring
	CheckDatabase, CheckRedis func(context.Context) error
	Client                    *http.Client
	mu                        sync.Mutex
	cached                    Snapshot
}

func New(cfg config.Monitoring, db, redis func(context.Context) error) *Service {
	return &Service{Config: cfg, CheckDatabase: db, CheckRedis: redis, Client: &http.Client{Timeout: 1500 * time.Millisecond, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (s *Service) get(ctx context.Context, target string) (*http.Response, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", target, nil)
	if e != nil {
		return nil, e
	}
	return s.Client.Do(req)
}
func (s *Service) probe(ctx context.Context, target string) bool {
	r, e := s.get(ctx, target)
	if e != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode == 200
}
func (s *Service) query(ctx context.Context, q Query, end time.Time) Metric {
	m := Metric{ID: q.ID, Unit: q.Unit, Status: "unavailable", History: []Point{}}
	values := url.Values{"query": {q.Expression}, "start": {strconv.FormatInt(end.Add(-15*time.Minute).Unix(), 10)}, "end": {strconv.FormatInt(end.Unix(), 10)}, "step": {"15"}, "timeout": {"1s"}}
	response, e := s.get(ctx, strings.TrimRight(s.Config.PrometheusURL, "/")+"/api/v1/query_range?"+values.Encode())
	if e != nil {
		return m
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return m
	}
	body, e := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if e != nil || len(body) > 1<<20 {
		return m
	}
	var result struct {
		Status string
		Data   struct {
			ResultType string
			Result     []struct{ Values [][2]json.RawMessage }
		}
	}
	if json.Unmarshal(body, &result) != nil || result.Status != "success" || result.Data.ResultType != "matrix" || len(result.Data.Result) > 1 {
		return m
	}
	m.Status = "no_data"
	if len(result.Data.Result) == 0 {
		return m
	}
	points := result.Data.Result[0].Values
	if len(points) > 61 {
		return Metric{ID: q.ID, Unit: q.Unit, Status: "unavailable", History: []Point{}}
	}
	previous := float64(0)
	for _, pair := range points {
		var timestamp float64
		var raw string
		if json.Unmarshal(pair[0], &timestamp) != nil || json.Unmarshal(pair[1], &raw) != nil || math.IsNaN(timestamp) || math.IsInf(timestamp, 0) || timestamp <= previous || timestamp < float64(end.Add(-15*time.Minute).Unix()) || timestamp > float64(end.Unix()) {
			return Metric{ID: q.ID, Unit: q.Unit, Status: "unavailable", History: []Point{}}
		}
		previous = timestamp
		var value *float64
		if parsed, e := strconv.ParseFloat(raw, 64); e == nil && !math.IsNaN(parsed) && !math.IsInf(parsed, 0) {
			value = &parsed
		}
		m.History = append(m.History, Point{timestamp, value})
	}
	// Preserve the full time window and gaps instead of stretching a short series across 15 minutes.
	indexed := make(map[float64]*float64, len(m.History))
	for _, point := range m.History {
		indexed[point.Timestamp] = point.Value
	}
	m.History = make([]Point, 0, 61)
	for timestamp := end.Add(-15 * time.Minute).Unix(); timestamp <= end.Unix(); timestamp += 15 {
		at := float64(timestamp)
		m.History = append(m.History, Point{at, indexed[at]})
	}
	if len(m.History) > 0 {
		last := m.History[len(m.History)-1]
		if last.Timestamp >= float64(end.Add(-30*time.Second).Unix()) && last.Value != nil {
			m.Value = last.Value
			m.Status = "ok"
		}
	}
	return m
}
func (s *Service) Snapshot(parent context.Context) Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cached.CollectedAt.IsZero() && time.Since(s.cached.CollectedAt) < 5*time.Second {
		return s.cached
	}
	now := time.Now().UTC().Truncate(time.Second)
	result := Snapshot{Enabled: s.Config.Enabled, CollectedAt: now, RangeSeconds: 900, RefreshSeconds: 15, Services: []Health{}, Metrics: []Metric{}, Tools: []Tool{}, Warnings: []string{}}
	if !s.Config.Enabled {
		return result
	}
	result.Tools = []Tool{{"pprof_api", s.Config.APIProfileURL}, {"pprof_worker", s.Config.WorkerProfileURL}}
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	result.Services = []Health{{"api", "up", "request"}, {"postgres", "unknown", "direct"}, {"redis", "unknown", "direct"}, {"worker", "unknown", "readiness"}, {"prometheus", "unknown", "readiness"}, {"rabbitmq", "unknown", "worker_metric"}}
	result.Metrics = make([]Metric, len(Queries))
	var wg sync.WaitGroup
	for index, check := range map[int]func(context.Context) error{1: s.CheckDatabase, 2: s.CheckRedis} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if check == nil {
				return
			}
			result.Services[index].Status = "down"
			if check(ctx) == nil {
				result.Services[index].Status = "up"
			}
		}()
	}
	for index, target := range map[int]string{3: s.Config.WorkerURL, 4: strings.TrimRight(s.Config.PrometheusURL, "/") + "/-/ready"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result.Services[index].Status = "down"
			if s.probe(ctx, target) {
				result.Services[index].Status = "up"
			}
		}()
	}
	for index, q := range Queries {
		wg.Add(1)
		go func() { defer wg.Done(); result.Metrics[index] = s.query(ctx, q, now) }()
	}
	wg.Wait()
	for _, m := range result.Metrics {
		if m.Status == "unavailable" {
			result.Warnings = append(result.Warnings, "metrics_unavailable")
			break
		}
	}
	for _, m := range result.Metrics {
		if m.ID == "broker" && m.Value != nil {
			result.Services[5].Status = "down"
			if *m.Value == 1 {
				result.Services[5].Status = "up"
			}
		}
	}
	// An unreachable worker must not leave an old broker sample looking healthy.
	if result.Services[3].Status != "up" && result.Services[5].Status == "up" {
		result.Services[5].Status = "unknown"
	}
	if parent.Err() != nil {
		result.Warnings = append(result.Warnings, "request_cancelled")
		return result
	}
	s.cached = result
	return result
}

package monitoring

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ecommerce.local/base/internal/config"
)

func TestSnapshotFiniteDataCacheAndPartialFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query_range" {
			w.WriteHeader(200)
			return
		}
		if r.URL.Query().Get("step") != "15" {
			t.Error("unbounded query step")
		}
		end := r.URL.Query().Get("end")
		value := "1"
		if strings.Contains(r.URL.Query().Get("query"), "histogram_quantile") {
			value = "NaN"
		}
		fmt.Fprintf(w, `{"status":"success","data":{"resultType":"matrix","result":[{"values":[[%s,"%s"]]}]}}`, end, value)
	}))
	defer server.Close()
	cfg := config.Monitoring{Enabled: true, PrometheusURL: server.URL, WorkerURL: server.URL}
	s := New(cfg, func(context.Context) error { return nil }, func(context.Context) error { return nil })
	first := s.Snapshot(context.Background())
	if first.Services[5].Status != "up" || len(first.Metrics) != len(Queries) {
		t.Fatal("snapshot missing data")
	}
	for _, m := range first.Metrics {
		if m.ID == "latency_p95" && (m.Value != nil || m.Status != "no_data") {
			t.Fatal("NaN turned into a misleading numeric value")
		}
	}
	second := s.Snapshot(context.Background())
	if !second.CollectedAt.Equal(first.CollectedAt) {
		t.Fatal("cache was bypassed")
	}
	server.Close()
	s.cached.CollectedAt = time.Time{}
	failed := s.Snapshot(context.Background())
	if failed.Services[4].Status != "down" || failed.Services[5].Status != "unknown" || len(failed.Warnings) == 0 {
		t.Fatal("provider failure was hidden")
	}
	for _, m := range failed.Metrics {
		if m.Status != "unavailable" || m.Value != nil {
			t.Fatal("provider failure became zero")
		}
	}
}
func TestDisabledMonitorDoesNotProbe(t *testing.T) {
	s := New(config.Monitoring{}, func(context.Context) error { t.Fatal("disabled probe"); return nil }, nil)
	if got := s.Snapshot(context.Background()); got.Enabled || len(got.Metrics) > 0 {
		t.Fatal("disabled collector queried provider")
	}
}

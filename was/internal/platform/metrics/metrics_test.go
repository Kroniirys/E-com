package metrics

import (
	"testing"
	"time"
)

func TestHistogramBucketsAreCumulativeAndIncludeLongRequests(t *testing.T) {
	HTTP("/metric-test", 200, 20*time.Millisecond)
	HTTP("/metric-test", 500, 20*time.Second)
	mu.Lock()
	defer mu.Unlock()
	for key, want := range map[string]float64{`ecom_http_duration_seconds_bucket{route="/metric-test",le="0.01"}`: 0, `ecom_http_duration_seconds_bucket{route="/metric-test",le="0.025"}`: 1, `ecom_http_duration_seconds_bucket{route="/metric-test",le="+Inf"}`: 2, `ecom_http_duration_seconds_count{route="/metric-test"}`: 2} {
		if values[key] != want {
			t.Errorf("%s=%g", key, values[key])
		}
	}
}

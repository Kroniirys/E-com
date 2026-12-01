package config

import "testing"

func TestMonitorAndProfilerConfigurationGuards(t *testing.T) {
	for _, address := range []string{"public.example:6060", "192.0.2.1:6060", "127.0.0.1:0", ":99999"} {
		if _, e := LoadProfiling(func(k string) string {
			if k == "API_PPROF_ADDR" {
				return address
			}
			return ""
		}, "api", "development"); e == nil {
			t.Errorf("unsafe profile bind accepted: %s", address)
		}
	}
	if _, e := LoadProfiling(func(k string) string {
		if k == "API_PPROF_ADDR" {
			return ":6060"
		}
		return ""
	}, "api", "production"); e == nil {
		t.Fatal("wildcard profiling accepted outside development/test")
	}
	for _, target := range []string{"http://user:secret@localhost:9090", "http://localhost:9090/?x=secret", "file:///tmp/data", "http://localhost:9090/path"} {
		if _, e := LoadMonitoring(func(k string) string {
			if k == "MONITORING_PROMETHEUS_URL" {
				return target
			}
			return ""
		}); e == nil {
			t.Fatal("unsafe monitoring URL accepted")
		}
	}
	p, e := LoadProfiling(func(string) string { return "" }, "worker", "development")
	if e != nil || p.Enabled || p.Address != "127.0.0.1:6061" {
		t.Fatal("profiling defaults changed")
	}
}

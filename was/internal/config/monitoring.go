package config

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type Profiling struct {
	Enabled bool
	Address string
}
type Monitoring struct {
	Enabled                         bool
	PrometheusURL, WorkerURL        string
	APIProfileURL, WorkerProfileURL string
}

func configBool(get func(string) string, key string, fallback bool) (bool, error) {
	if value := get(key); value != "" {
		b, e := strconv.ParseBool(value)
		if e != nil {
			return false, errors.New(key + " must be a boolean")
		}
		return b, nil
	}
	return fallback, nil
}
func LoadProfiling(get func(string) string, role, environment string) (Profiling, error) {
	enabled, e := configBool(get, "PPROF_ENABLED", false)
	if e != nil {
		return Profiling{}, e
	}
	addr := get("API_PPROF_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6060"
	}
	if role == "worker" {
		addr = get("WORKER_PPROF_ADDR")
		if addr == "" {
			addr = "127.0.0.1:6061"
		}
	}
	host, port, err := net.SplitHostPort(addr)
	n, parseErr := strconv.Atoi(port)
	if err != nil || parseErr != nil || n < 1 || n > 65535 {
		return Profiling{}, errors.New("pprof address requires a valid host and port")
	}
	ip := net.ParseIP(host)
	local := ip != nil && ip.IsLoopback()
	containerBind := (host == "" || (ip != nil && ip.IsUnspecified())) && (environment == "development" || environment == "test")
	if !local && !containerBind {
		return Profiling{}, errors.New("pprof requires loopback; wildcard bind is allowed only in development/test containers")
	}
	return Profiling{enabled, addr}, nil
}
func LoadMonitoring(get func(string) string) (Monitoring, error) {
	enabled, e := configBool(get, "MONITORING_ENABLED", true)
	if e != nil {
		return Monitoring{}, e
	}
	value := func(key, fallback string) string {
		if raw := get(key); raw != "" {
			return raw
		}
		return fallback
	}
	c := Monitoring{Enabled: enabled,
		PrometheusURL:    value("MONITORING_PROMETHEUS_URL", "http://127.0.0.1:9090"),
		WorkerURL:        value("MONITORING_WORKER_URL", "http://127.0.0.1:8082/health/ready"),
		APIProfileURL:    value("MONITORING_API_PPROF_URL", "http://127.0.0.1:6060/debug/pprof/"),
		WorkerProfileURL: value("MONITORING_WORKER_PPROF_URL", "http://127.0.0.1:6061/debug/pprof/")}

	for _, raw := range []string{c.PrometheusURL, c.WorkerURL, c.APIProfileURL, c.WorkerProfileURL} {
		u, err := url.Parse(raw)
		if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(raw) > 2048 {
			return Monitoring{}, errors.New("monitoring URLs require HTTP(S), without credentials, query or fragment")
		}
	}
	u, _ := url.Parse(c.PrometheusURL)
	if strings.Trim(u.Path, "/") != "" {
		return Monitoring{}, errors.New("monitoring Prometheus URL must be an origin without a path")
	}
	return c, nil
}

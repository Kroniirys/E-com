package config

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type binding struct{ key, env, kind string }

var bindings = []binding{
	{"simulation.fixture", "SIMULATOR_FIXTURE", "string"}, {"simulation.base_url", "SIMULATOR_BASE_URL", "string"}, {"simulation.origin", "SIMULATOR_ORIGIN", "string"}, {"simulation.users", "SIMULATOR_USERS", "int"},
	{"simulation.mode", "SIMULATOR_MODE", "string"}, {"simulation.scenario", "SIMULATOR_SCENARIO", "string"}, {"simulation.duration", "SIMULATOR_DURATION", "string"}, {"simulation.pace", "SIMULATOR_PACE", "string"}, {"simulation.max_orders", "SIMULATOR_MAX_ORDERS", "int"}, {"simulation.report", "SIMULATOR_REPORT", "string"},
	{"profiling.enabled", "PPROF_ENABLED", "bool"}, {"profiling.api_address", "API_PPROF_ADDR", "string"}, {"profiling.worker_address", "WORKER_PPROF_ADDR", "string"},
	{"monitoring.enabled", "MONITORING_ENABLED", "bool"}, {"monitoring.prometheus_url", "MONITORING_PROMETHEUS_URL", "string"}, {"monitoring.worker_url", "MONITORING_WORKER_URL", "string"},
	{"monitoring.api_pprof_url", "MONITORING_API_PPROF_URL", "string"}, {"monitoring.worker_pprof_url", "MONITORING_WORKER_PPROF_URL", "string"},
	{"app.environment", "APP_ENV", "string"}, {"app.version", "APP_VERSION", "string"},
	{"http.address", "HTTP_ADDR", "string"}, {"http.allowed_origins", "ALLOWED_ORIGINS", "list"}, {"http.trusted_proxies", "TRUSTED_PROXIES", "list"},
	{"http.request_timeout", "REQUEST_TIMEOUT", "string"}, {"http.shutdown_timeout", "SHUTDOWN_TIMEOUT", "string"},
	{"database.url", "DATABASE_URL", "string"}, {"database.timeout", "DB_TIMEOUT", "string"},
	{"auth.jwt_secret", "AUTH_JWT_SECRET", "string"}, {"redis.url", "REDIS_URL", "string"}, {"redis.rate_limit_prefix", "RATE_LIMIT_PREFIX", "string"},
	{"payments.mock_enabled", "MOCK_PAYMENTS_ENABLED", "bool"}, {"cache.enabled", "CACHE_ENABLED", "bool"},
	{"broker.url", "RABBITMQ_URL", "string"}, {"broker.prefix", "BROKER_PREFIX", "string"}, {"worker.http_address", "WORKER_HTTP_ADDR", "string"},
	{"healthcheck.url", "HEALTHCHECK_URL", "string"},
	{"seed.store_name", "SEED_STORE_NAME", "string"}, {"seed.shipping_fee_vnd", "SEED_SHIPPING_FEE_VND", "int"},
	{"seed.catalog_data", "SEED_CATALOG_DATA", "bool"}, {"seed.catalog_image_base", "SEED_CATALOG_IMAGE_BASE", "string"},
	{"seed.demo_data", "SEED_DEMO_DATA", "bool"}, {"seed.phase04_data", "SEED_PHASE04_DATA", "bool"},
	{"seed.admin_email", "SEED_ADMIN_EMAIL", "string"}, {"seed.admin_password", "SEED_ADMIN_PASSWORD", "string"},
	{"seed.customer_email", "SEED_CUSTOMER_EMAIL", "string"}, {"seed.customer_password", "SEED_CUSTOMER_PASSWORD", "string"},
	{"test.database_url", "TEST_DATABASE_URL", "string"},
}

// Source owns its Viper instance; no process environment or global Viper state is mutated.
type Source struct {
	v    *viper.Viper
	File string
}

func NewSource(path string) (*Source, error) {
	v := viper.New()
	if path == "" {
		path = os.Getenv("ECOM_CONFIG")
	}
	if path == "" {
		for _, candidate := range []string{"config.toml", "configs/config.toml", "was/configs/config.toml"} {
			_, err := os.Stat(candidate)
			if err == nil {
				path = candidate
				break
			}
			if !errors.Is(err, os.ErrNotExist) {
				return nil, errors.New("cannot inspect configuration file")
			}
		}
	}
	if path != "" {
		if strings.ToLower(filepath.Ext(path)) != ".toml" {
			return nil, errors.New("configuration file must have .toml extension")
		}
		v.SetConfigFile(path)
		v.SetConfigType("toml")
		if err := v.ReadInConfig(); err != nil {
			return nil, errors.New("cannot read configuration TOML; check file access and syntax")
		}
		known := map[string]binding{}
		for _, b := range bindings {
			known[b.key] = b
		}
		for _, key := range v.AllKeys() {
			b, ok := known[key]
			if !ok {
				return nil, errors.New("configuration TOML contains an unsupported key")
			}
			valid := false
			switch b.kind {
			case "string":
				_, valid = v.Get(key).(string)
			case "bool":
				_, valid = v.Get(key).(bool)
			case "int":
				_, valid = v.Get(key).(int64)
			case "list":
				values, ok := v.Get(key).([]interface{})
				valid = ok
				for _, value := range values {
					if _, ok := value.(string); !ok {
						valid = false
					}
				}
				if _, ok := v.Get(key).([]string); ok {
					valid = true
				}
			}
			if !valid {
				return nil, errors.New("configuration TOML contains a value with an invalid type")
			}
		}
	}
	for _, b := range bindings {
		if err := v.BindEnv(b.key, b.env); err != nil {
			return nil, errors.New("cannot bind configuration environment")
		}
	}
	return &Source{v: v, File: path}, nil
}

// BindFlag keeps unchanged flag defaults from shadowing file values.
func (s *Source) BindFlag(key string, flag *pflag.Flag) error { return s.v.BindPFlag(key, flag) }
func (s *Source) Get(env string) string {
	for _, b := range bindings {
		if b.env == env {
			if !s.v.IsSet(b.key) {
				return ""
			}
			if b.kind == "list" {
				value := s.v.Get(b.key)
				if raw, ok := value.(string); ok {
					return raw
				}
				return strings.Join(s.v.GetStringSlice(b.key), ",")
			}
			raw := s.v.GetString(b.key)
			if b.kind == "bool" {
				if parsed, err := strconv.ParseBool(raw); err == nil {
					return strconv.FormatBool(parsed)
				}
			}
			return raw
		}
	}
	// Destructive-operation acknowledgements remain environment-only.
	return os.Getenv(env)
}
func (s *Source) Validate() error {
	switch s.Get("APP_ENV") {
	case "", "development", "test", "production":
	default:
		return errors.New("APP_ENV must be development, test or production")
	}

	for _, b := range bindings {
		if b.kind == "bool" {
			if raw := s.Get(b.env); raw != "" {
				if _, err := strconv.ParseBool(raw); err != nil {
					return errors.New(b.env + " must be a boolean")
				}
			}
		}
	}
	return nil
}

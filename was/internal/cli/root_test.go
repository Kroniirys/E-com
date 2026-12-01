package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpAndArgumentValidationNeedNoConfig(t *testing.T) {
	t.Setenv("ECOM_CONFIG", filepath.Join(t.TempDir(), "missing.toml"))
	for _, args := range [][]string{{"--help"}, {"api", "--help"}, {"migrate", "--help"}, {"events", "replay", "--help"}, {"importcatalog", "--help"}, {"--version"}} {
		root := NewRoot()
		root.SetArgs(args)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		if err := root.Execute(); err != nil || out.Len() == 0 {
			t.Fatalf("help/version failed: %v %v", args, err)
		}
	}
	for _, args := range [][]string{{"api", "unexpected"}, {"migrate", "invalid"}, {"events", "replay", "unknown"}, {"importcatalog", "--apply", "--validate-only"}, {"api", "--unknown"}} {
		root := NewRoot()
		root.SetArgs(args)
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		if root.Execute() == nil {
			t.Fatalf("invalid args accepted: %v", args)
		}
	}
}
func TestConfigCheckUsesTOMLAndFlags(t *testing.T) {
	for _, key := range []string{"APP_ENV", "HTTP_ADDR", "APP_VERSION", "DATABASE_URL", "REDIS_URL", "AUTH_JWT_SECRET", "CACHE_ENABLED", "MOCK_PAYMENTS_ENABLED", "TRUSTED_PROXIES", "ALLOWED_ORIGINS", "REQUEST_TIMEOUT", "SHUTDOWN_TIMEOUT", "DB_TIMEOUT", "ECOM_CONFIG"} {
		t.Setenv(key, "")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	body := `[app]
environment="test"
[database]
url="postgres://example:private-password@127.0.0.1:5432/ecom_test?sslmode=disable"
[auth]
jwt_secret="0123456789abcdef0123456789abcdef"
[redis]
url="redis://127.0.0.1:6379/0"
[payments]
mock_enabled=false
`
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	root := NewRoot()
	root.SetArgs([]string{"config", "check", "--config", path, "--env", "development", "--mock-payments-enabled=false"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Configuration valid") || strings.Contains(out.String(), "private-password") || strings.Contains(out.String(), "0123456789") {
		t.Fatal("config check output missing or leaked secrets")
	}
	root = NewRoot()
	root.SetArgs([]string{"config", "check", "--config", path, "--env", "production"})
	root.SetOut(&bytes.Buffer{})
	if root.Execute() == nil {
		t.Fatal("TLS validation was bypassed by TOML")
	}
}

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func sourceEnv(t *testing.T) {
	t.Helper()
	for _, b := range bindings {
		t.Setenv(b.env, "")
	}
	t.Setenv("ECOM_CONFIG", "")
	t.Chdir(t.TempDir())
}
func tomlFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "private.toml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestTOMLPrecedenceAndTypes(t *testing.T) {
	sourceEnv(t)
	path := tomlFile(t, `[app]
environment="test"
[http]
address=":9000"
allowed_origins=["http://localhost:5173","http://localhost:8081"]
trusted_proxies=[]
[cache]
enabled=false
[seed]
shipping_fee_vnd=0
`)
	t.Setenv("HTTP_ADDR", ":9001")
	s, e := NewSource(path)
	if e != nil {
		t.Fatal(e)
	}
	f := pflag.NewFlagSet("test", pflag.ContinueOnError)
	f.String("http-addr", "default", "address")
	f.Bool("cache-enabled", true, "cache")
	if err := s.BindFlag("http.address", f.Lookup("http-addr")); err != nil {
		t.Fatal(err)
	}
	if err := s.BindFlag("cache.enabled", f.Lookup("cache-enabled")); err != nil {
		t.Fatal(err)
	}
	if s.Get("HTTP_ADDR") != ":9001" || s.Get("CACHE_ENABLED") != "false" || s.Get("SEED_SHIPPING_FEE_VND") != "0" || s.Get("ALLOWED_ORIGINS") != "http://localhost:5173,http://localhost:8081" {
		t.Fatal("env/file/list/bool/zero precedence broken")
	}
	if e := f.Parse([]string{"--http-addr=:9002", "--cache-enabled=true"}); e != nil {
		t.Fatal(e)
	}
	if s.Get("HTTP_ADDR") != ":9002" || s.Get("CACHE_ENABLED") != "true" {
		t.Fatal("explicit flag did not win")
	}
	t.Setenv("CACHE_ENABLED", "FALSE")
	s2, e := NewSource(path)
	if e != nil || s2.Get("CACHE_ENABLED") != "false" {
		t.Fatal("boolean env was not canonicalized")
	}
	t.Setenv("HTTP_ADDR", "")
	if s2.Get("HTTP_ADDR") != ":9000" {
		t.Fatal("empty environment did not fall back to file")
	}
	s3, e := NewSource("")
	if e != nil || s3.Get("CACHE_ENABLED") != "false" || s3.Get("HTTP_ADDR") != "" {
		t.Fatal("config instances leaked file values")
	}
	t.Setenv("CACHE_ENABLED", "maybe")
	if s3.Validate() == nil {
		t.Fatal("invalid bool env accepted")
	}
}
func TestTOMLErrorRedactionAndDiscovery(t *testing.T) {
	sourceEnv(t)
	for _, body := range []string{`[auth]
jwt_secret="secret-unclosed`, "[database]\npassword=\"supersecret\"", "[cache]\nenabled=\"supersecret\"", "[http]\nallowed_origins=[1]", "[seed]\nshipping_fee_vnd=\"30000\""} {
		_, err := NewSource(tomlFile(t, body))
		if err == nil {
			t.Fatal("invalid TOML accepted")
		}
		if strings.Contains(err.Error(), "supersecret") || strings.Contains(err.Error(), "secret-unclosed") {
			t.Fatal("secret leaked through parser error")
		}
	}
	if _, err := NewSource("missing.toml"); err == nil {
		t.Fatal("explicit missing file ignored")
	}
	path := tomlFile(t, "[app]\nenvironment=\"test\"\n")
	t.Setenv("ECOM_CONFIG", path)
	s, err := NewSource("")
	if err != nil || s.Get("APP_ENV") != "test" {
		t.Fatal("ECOM_CONFIG ignored")
	}
	override := tomlFile(t, "[app]\nenvironment=\"development\"\n")
	s, err = NewSource(override)
	if err != nil || s.Get("APP_ENV") != "development" {
		t.Fatal("explicit config did not override ECOM_CONFIG")
	}
	t.Setenv("ECOM_CONFIG", "")
	if err := os.WriteFile("config.toml", []byte("[app]\nenvironment=\"test\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = NewSource("")
	if err != nil || s.Get("APP_ENV") != "test" {
		t.Fatal("default discovery failed")
	}
}

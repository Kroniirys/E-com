package simulator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func sampleFixture(base string) Fixture {
	run := uuid.NewString()
	product, empty := uuid.NewString(), uuid.NewString()
	prefix := "SIM-" + strings.ToUpper(run) + "-"
	return Fixture{Version: 1, RunID: run, Database: "sim_test", BaseURL: base, Origin: base, CreatedAt: time.Now().UTC(), Admin: Account{ID: uuid.NewString(), Email: "sim-" + run + "-admin@sim.test", Password: "private-simulator-password"}, Buyers: []Account{{ID: uuid.NewString(), Email: "sim-" + run + "-buyer@sim.test", Password: "private-simulator-password", AddressID: uuid.NewString(), ProductID: product}}, Products: []Product{{product, prefix + "A"}, {empty, prefix + "EMPTY"}}, EmptyProductID: empty, Coupon: prefix + "COUPON"}
}
func TestFixtureAndTargetGuards(t *testing.T) {
	for _, target := range []string{"https://example.com:443", "http://localhost:8080", "http://127.0.0.1:8080/path", "http://user:secret@127.0.0.1:8080", "http://127.0.0.1:99999"} {
		if Target(target) == nil {
			t.Errorf("unsafe target accepted: %s", target)
		}
	}
	if e := Origin("http://localhost:8081"); e != nil {
		t.Fatal(e)
	}
	f := sampleFixture("http://127.0.0.1:8080")
	if e := f.Validate(); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "fixture.json")
	data, _ := json.Marshal(f)
	_ = os.WriteFile(path, data, 0600)
	if _, e := ReadFixture(path); e != nil {
		t.Fatal(e)
	}
	_ = os.Chmod(path, 0644)
	if _, e := ReadFixture(path); e == nil {
		t.Fatal("public fixture accepted")
	}
	f.Products[0].SKU = "REAL-PRODUCT"
	if f.Validate() == nil {
		t.Fatal("non-owned SKU accepted")
	}
	if Guard("development", "postgres://u:p@127.0.0.1:5432/sim_test", "sim_test") == nil {
		t.Fatal("development guard accepted")
	}
	if Guard("test", "postgres://u:p@127.0.0.1:5432/real", "real") == nil {
		t.Fatal("non-test database accepted")
	}
}
func TestReadOnlyPreflightRefusesWrongBackendBeforeLogin(t *testing.T) {
	var writes atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writes.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/foundation" {
			_, _ = w.Write([]byte(`{"data":{"environment":"development"}}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"id": strings.TrimPrefix(r.URL.Path, "/api/v1/products/"), "sku": "real-sku"}})
	}))
	defer server.Close()
	runner, e := New(sampleFixture(server.URL), Options{Mode: "smoke", Scenario: "mixed", Duration: time.Minute, Pace: 10 * time.Millisecond, MaxOrders: 10})
	if e != nil {
		t.Fatal(e)
	}
	if runner.Preflight(context.Background()) == nil || writes.Load() != 0 {
		t.Fatal("target identity was not checked before writes")
	}
}
func TestRefreshUsesCookiesAndPreservesIdempotency(t *testing.T) {
	var refresh atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "refresh_token", Value: "private-refresh", Path: "/api/v1/auth"})
			_, _ = w.Write([]byte(`{"data":{"access_token":"private-old-token"}}`))
		case "/api/v1/auth/refresh":
			cookie, e := r.Cookie("refresh_token")
			if e != nil || cookie.Value != "private-refresh" {
				t.Error("refresh cookie missing")
			}
			refresh.Add(1)
			_, _ = w.Write([]byte(`{"data":{"access_token":"private-new-token"}}`))
		default:
			if r.Header.Get("Authorization") == "Bearer private-old-token" {
				w.WriteHeader(401)
				_, _ = w.Write([]byte(`{"error":{"code":"UNAUTHORIZED"}}`))
				return
			}
			if r.Header.Get("Idempotency-Key") != "sim-idempotency-key" {
				t.Error("idempotency key changed")
			}
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
		}
	}))
	defer server.Close()
	f := sampleFixture(server.URL)
	report := NewReporter("test", f.RunID)
	client := NewClient(f, f.Admin, &Gate{}, report)
	if e := client.Login(context.Background()); e != nil {
		t.Fatal(e)
	}
	response, e := client.Call(context.Background(), "POST", "/api/v1/test", map[string]int{"quantity": 1}, "sim-idempotency-key", true)
	if e != nil || response.Status != 201 || refresh.Load() != 1 {
		t.Fatal("refresh failed")
	}
	data, _ := json.Marshal(report.Snapshot("done"))
	for _, secret := range []string{f.Admin.Password, "private-refresh", "private-old-token", "private-new-token"} {
		if strings.Contains(string(data), secret) {
			t.Fatal("credential leaked into report")
		}
	}
}
func TestRateLimitBackoffStopsOnCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error":{"code":"RATE_LIMITED"}}`))
	}))
	defer server.Close()
	f := sampleFixture(server.URL)
	client := NewClient(f, f.Admin, &Gate{}, NewReporter("test", f.RunID))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, e := client.Call(ctx, "GET", "/test", nil, "", false); e == nil || time.Since(started) > time.Second {
		t.Fatal("rate-limit sleep ignored cancellation")
	}
}
func TestReportSamplesRemainBoundedAndRaceSafe(t *testing.T) {
	r := NewReporter("test", "fixture")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				r.request(200, time.Millisecond)
				_ = r.Snapshot("running")
			}
		}()
	}
	wg.Wait()
	s := r.Snapshot("done")
	if s.Requests != 8000 || s.LatencySampleCount != 2000 || s.LatencyP95MS == nil {
		t.Fatal("unbounded report or lost requests")
	}
	r.cycle("capped", &StepError{Stage: "fallback", Code: "FAILED"}, true)
	if r.Snapshot("done").Scenarios["capped"].Failed != 1 {
		t.Fatal("cap fallback concealed a failed browse")
	}
	if r.reserve(1) != true || r.reserve(1) != false {
		t.Fatal("order cap was not enforced")
	}
}

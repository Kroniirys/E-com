//go:build integration

package integration

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"ecommerce.local/base/internal/modules/auth"
	"ecommerce.local/base/internal/simulator"
	"github.com/golang-jwt/jwt/v5"
)

func TestSimulatorFixtureUsesAtomicServiceWrites(t *testing.T) {
	f := fixture(t)
	u, _ := url.Parse(f.DSN)
	name := strings.TrimPrefix(u.Path, "/")
	beforeUsers := count(t, f, "users", "true")
	beforeProducts := count(t, f, "products", "true")
	beforeEvents := count(t, f, "outbox_events", "true")
	if e := f.DB.Exec(`CREATE FUNCTION sim_reject_empty() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.sku LIKE 'SIM-%-EMPTY' THEN RAISE EXCEPTION 'fixture rejection'; END IF; RETURN NEW; END $$; CREATE TRIGGER sim_reject_empty BEFORE INSERT ON products FOR EACH ROW EXECUTE FUNCTION sim_reject_empty()`).Error; e != nil {
		t.Fatal(e)
	}
	if _, e := simulator.Prepare(context.Background(), f.DB, name, "http://127.0.0.1:8080", "http://localhost:8081", 2); e == nil {
		t.Fatal("forced fixture failure accepted")
	}
	if count(t, f, "users", "true") != beforeUsers || count(t, f, "products", "true") != beforeProducts || count(t, f, "outbox_events", "true") != beforeEvents {
		t.Fatal("partial fixture survived transaction rollback")
	}
	if e := f.DB.Exec("DROP TRIGGER sim_reject_empty ON products").Error; e != nil {
		t.Fatal(e)
	}
	prepared, e := simulator.Prepare(context.Background(), f.DB, name, "http://127.0.0.1:8080", "http://localhost:8081", 2)
	if e != nil {
		t.Fatal(e)
	}
	if e = prepared.Validate(); e != nil {
		t.Fatal(e)
	}
	if count(t, f, "users", "true") != beforeUsers+3 || count(t, f, "products", "true") != beforeProducts+3 {
		t.Fatal("fixture size differs")
	}
	if count(t, f, "inventory_transactions", "actor_id='"+prepared.Admin.ID+"'") != 2 {
		t.Fatal("initial stock bypassed ledger")
	}
}

func TestSimulatorRefreshesARealExpiredAccessToken(t *testing.T) {
	f := fixture(t)
	prepared := simulator.Fixture{BaseURL: f.Server.URL, Origin: testOrigin}
	account := simulator.Account{ID: f.Customer.ID, Email: f.Customer.Email, Password: testPassword}
	reporter := simulator.NewReporter("refresh-test", "fixture")
	client := simulator.NewClient(prepared, account, &simulator.Gate{}, reporter)
	if e := client.Login(context.Background()); e != nil {
		t.Fatal(e)
	}
	claims := auth.Claims{}
	if _, e := jwt.ParseWithClaims(client.Token, &claims, func(token *jwt.Token) (any, error) { return f.Auth.Secret, nil }, jwt.WithValidMethods([]string{"HS256"})); e != nil {
		t.Fatal(e)
	}
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	expired, e := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(f.Auth.Secret)
	if e != nil {
		t.Fatal(e)
	}
	client.Token = expired
	response, e := client.Call(context.Background(), "GET", "/api/v1/auth/me", nil, "", true)
	if e != nil || response.Status != 200 {
		t.Fatalf("real cookie refresh failed: %v status=%d", e, response.Status)
	}
	if reporter.Snapshot("done").Statuses["401"] != 1 {
		t.Fatal("expired token did not exercise the refresh path")
	}
}

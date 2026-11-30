//go:build integration

package integration

import (
	"context"
	"ecommerce.local/base/internal/database"
	"ecommerce.local/base/migrations"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"strings"
	"testing"
)

func TestPhase06SecurityNegativeInputs(t *testing.T) {
	f := fixture(t)
	product := f.product(t, "Security product", "Active")
	before := count(t, f, "users", "true")
	code, body, _ := f.request(t, "GET", "/api/v1/products?q=%27%20OR%201%3D1%20--", "", nil, "", nil)
	assertStatus(t, code, 200, body)
	var result struct{ Data struct{ Total int64 } }
	if e := json.Unmarshal(body, &result); e != nil || result.Data.Total != 0 {
		t.Fatal("search input escaped its literal scope")
	}
	if count(t, f, "users", "true") != before {
		t.Fatal("search changed user data")
	}
	token := f.login(t, f.Customer.Email).AccessToken
	code, body, _ = f.request(t, "PATCH", "/api/v1/me", token, map[string]any{"name": strings.Repeat("x", (1<<20)+1)}, "", nil)
	assertStatus(t, code, 400, body)
	if strings.Contains(string(body), "SQLSTATE") || strings.Contains(string(body), "password_hash") {
		t.Fatal("internal error details leaked")
	}
	code, body, _ = f.request(t, "GET", "/api/v1/products/"+product.ID, "", nil, "", map[string]string{"Origin": "http://evil.test"})
	assertStatus(t, code, 403, body)
}

func TestPhase06TrustedProxyRateIsolation(t *testing.T) {
	f := fixture(t)
	engine := f.Server.Config.Handler.(*gin.Engine)
	if err := engine.SetTrustedProxies([]string{"127.0.0.1/32"}); err != nil {
		t.Fatal(err)
	}
	bad := map[string]any{"email": "nobody@phase06.test", "password": testPassword}
	for i := 0; i < 6; i++ {
		code, body, _ := f.request(t, "POST", "/api/v1/auth/login", "", bad, "", map[string]string{"X-Forwarded-For": "198.51.100.10"})
		want := 401
		if i == 5 {
			want = 429
		}
		assertStatus(t, code, want, body)
	}
	code, body, _ := f.request(t, "POST", "/api/v1/auth/login", "", map[string]any{"email": f.Customer.Email, "password": testPassword}, "", map[string]string{"X-Forwarded-For": "203.0.113.20"})
	assertStatus(t, code, 200, body)
	for i := 0; i < 21; i++ {
		code, body, _ = f.request(t, "POST", "/api/v1/auth/refresh", "", nil, "", map[string]string{"X-Forwarded-For": "198.51.100.10"})
		want := 401
		if i == 20 {
			want = 429
		}
		assertStatus(t, code, want, body)
	}
	code, body, _ = f.request(t, "POST", "/api/v1/auth/refresh", "", nil, "", map[string]string{"X-Forwarded-For": "203.0.113.20"})
	assertStatus(t, code, 401, body)
	if err := engine.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		header := "198.51.100.10"
		if i%2 == 0 {
			header = "203.0.113.20"
		}
		code, body, _ = f.request(t, "POST", "/api/v1/auth/login", "", bad, "", map[string]string{"X-Forwarded-For": header})
		want := 401
		if i == 5 {
			want = 429
		}
		assertStatus(t, code, want, body)
	}
}

func TestPhase06UpgradeFourToFivePreservesData(t *testing.T) {
	db, dsn := isolatedDB(t)
	m, e := migrations.New(dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	if e = m.Steps(4); e != nil {
		t.Fatal(e)
	}
	if e = database.Seed(context.Background(), db, "Upgrade store", 30000); e != nil {
		t.Fatal(e)
	}
	if database.CheckReady(context.Background(), db) == nil {
		t.Fatal("schema4 accepted by schema5 application")
	}
	id := "06000000-0000-0000-0000-000000000001"
	if e = db.Exec("INSERT INTO products(id,sku,name,price_minor,original_price_minor,status) VALUES (?,'UPGRADE-P06','Upgrade fixture',123,456,'Active')", id).Error; e != nil {
		t.Fatal(e)
	}
	if e = db.Exec("INSERT INTO inventory(product_id,quantity) VALUES (?,7)", id).Error; e != nil {
		t.Fatal(e)
	}
	if e = migrations.Up(m); e != nil {
		t.Fatal(e)
	}
	if e = database.CheckReady(context.Background(), db); e != nil {
		t.Fatal(e)
	}
	var snapshot struct{ Quantity, PriceMinor int64 }
	if e = db.Raw("SELECT quantity,price_minor FROM inventory JOIN products ON products.id=inventory.product_id WHERE products.id=?", id).Scan(&snapshot).Error; e != nil {
		t.Fatal(e)
	}
	if snapshot.Quantity != 7 || snapshot.PriceMinor != 123 {
		raw, _ := json.Marshal(snapshot)
		t.Fatal(string(raw))
	}
	if e = migrations.Up(m); e != nil {
		t.Fatal(e)
	}
}

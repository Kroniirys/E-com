// loadfixture prepares isolated test accounts; its stdout contains private tokens.
package main

import (
	"context"
	"ecommerce.local/base/internal/database"
	"ecommerce.local/base/internal/modules/auth"
	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/inventory"
	"ecommerce.local/base/internal/modules/users"
	"ecommerce.local/base/migrations"
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"
)

type buyer struct {
	Token   string `json:"token"`
	Address string `json:"address"`
	Email   string `json:"email"`
}
type fixture struct {
	Buyers   []buyer  `json:"buyers"`
	Products []string `json:"products"`
	Password string   `json:"password"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "isolated load fixture failed")
		os.Exit(1)
	}
}
func run() error {
	raw := os.Getenv("TEST_DATABASE_URL")
	u, parseErr := url.Parse(raw)
	if parseErr != nil || u == nil || !strings.HasPrefix(u.Path, "/ecom_phase06_") || u.Path != "/"+os.Getenv("EXPECTED_LOAD_DATABASE") || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") || u.Query().Get("search_path") != "" {
		return fmt.Errorf("unexpected load database")
	}
	if os.Getenv("APP_ENV") != "test" || os.Getenv("ALLOW_LOAD_FIXTURE") != "create-isolated-load-data" || !migrations.AllowTestReset("test", raw, "delete-test-schema") || len(os.Getenv("AUTH_JWT_SECRET")) < 32 {
		return fmt.Errorf("unsafe fixture configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := database.Open(ctx, raw)
	if err != nil {
		return err
	}
	pool, _ := db.DB()
	defer pool.Close()
	if err = database.CheckReady(ctx, db); err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	var admin, customer users.User
	if err = users.Query(db).Where("roles.code='Admin'").Take(&admin).Error; err != nil {
		return err
	}
	if err = users.Query(db).Where("u.email=?", os.Getenv("SEED_CUSTOMER_EMAIL")).Take(&customer).Error; err != nil {
		return err
	}
	f := fixture{Password: os.Getenv("SEED_CUSTOMER_PASSWORD")}
	runID := uuid.NewString()
	for i := 0; i < 10; i++ {
		p, e := catalog.New(db).SaveProduct(ctx, "", catalog.ProductInput{SKU: fmt.Sprintf("LOAD-%s-%d", runID, i), Name: fmt.Sprintf("Load fixture %d", i), Status: "Active", PriceMinor: 1000})
		if e != nil {
			return e
		}
		if _, e = inventory.New(db).Adjust(ctx, admin.ID, uuid.NewString(), inventory.Adjustment{ProductID: p.ID, Delta: 100000, Reason: "Isolated load fixture"}); e != nil {
			return e
		}
		f.Products = append(f.Products, p.ID)
	}
	for i := 0; i < 100; i++ {
		email := fmt.Sprintf("load-%s-%d@load.test", runID, i)
		u, e := users.Insert(db, users.Input{Email: email, Name: "Load Buyer", Role: "Customer", Status: "Active"}, customer.PasswordHash)
		if e != nil {
			return e
		}
		address, e := users.New(db).SaveAddress(ctx, u.ID, "", users.AddressInput{Recipient: "Load Buyer", Phone: "0901234567", Address: "Isolated load fixture", IsDefault: true})
		if e != nil {
			return e
		}
		sid := uuid.NewString()
		now := time.Now().UTC()
		if e = db.Exec("INSERT INTO auth_sessions(id,user_id,user_version,expires_at) VALUES (?,?,1,?)", sid, u.ID, now.Add(time.Hour)).Error; e != nil {
			return e
		}
		claims := auth.Claims{SessionID: sid, Version: 1, RegisteredClaims: jwt.RegisteredClaims{Issuer: "ecommerce-was", Subject: u.ID, Audience: jwt.ClaimStrings{"ecommerce-viewer"}, ExpiresAt: jwt.NewNumericDate(now.Add(auth.AccessTTL)), IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ID: uuid.NewString()}}
		token, e := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(os.Getenv("AUTH_JWT_SECRET")))
		if e != nil {
			return e
		}
		f.Buyers = append(f.Buyers, buyer{token, address.ID, email})
	}
	return json.NewEncoder(os.Stdout).Encode(f)
}

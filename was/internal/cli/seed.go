package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gorm.io/gorm"

	"ecommerce.local/base/internal/bootstrap"
	"ecommerce.local/base/internal/catalogimport"
	"ecommerce.local/base/internal/config"
	"ecommerce.local/base/internal/database"
)

func runSeed(get func(string) string) int {
	cfg, err := config.Load(get)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if cfg.Environment != "development" && cfg.Environment != "test" {
		fmt.Fprintln(os.Stderr, "seed is allowed only in development or test")
		return 1
	}
	name := get("SEED_STORE_NAME")
	fee, err := strconv.ParseInt(get("SEED_SHIPPING_FEE_VND"), 10, 64)
	if err != nil || name == "" {
		fmt.Fprintln(os.Stderr, "SEED_STORE_NAME and integer SEED_SHIPPING_FEE_VND are required")
		return 1
	}
	demo := get("SEED_DEMO_DATA") == "true"
	opts := bootstrap.DemoOptions{AdminEmail: get("SEED_ADMIN_EMAIL"), AdminPassword: get("SEED_ADMIN_PASSWORD"), CustomerEmail: get("SEED_CUSTOMER_EMAIL"), CustomerPassword: get("SEED_CUSTOMER_PASSWORD")}
	if demo {
		if err := opts.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, "demo seed requires distinct valid emails and passwords with at least 12 characters and at most 72 bytes")
			return 1
		}
	}
	phase04 := get("SEED_PHASE04_DATA") == "true"
	if phase04 && !demo {
		fmt.Fprintln(os.Stderr, "SEED_PHASE04_DATA requires SEED_DEMO_DATA=true")
		return 1
	}
	var manifest catalogimport.Manifest
	base := get("SEED_CATALOG_IMAGE_BASE")
	enabled := get("SEED_CATALOG_DATA")
	full := demo && (enabled == "true" || (enabled == "" && cfg.Environment == "development"))
	if full {
		u, parseErr := url.Parse(cfg.DatabaseURL)
		if parseErr != nil {
			fmt.Fprintln(os.Stderr, "invalid database URL")
			return 1
		}
		host := u.Hostname()
		if host != "localhost" && host != "postgres" && !net.ParseIP(host).IsLoopback() {
			fmt.Fprintln(os.Stderr, "catalog seed requires local PostgreSQL or the Compose postgres service")
			return 1
		}
		if base == "" {
			base = "http://localhost:5173/catalog-demo"
		}
		if err := catalogimport.ValidateImageBase(base); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		path := filepath.Join("data", "catalog", "normalized", "products.json")
		if _, err := os.Stat(path); os.IsNotExist(err) {
			path = filepath.Join("..", path)
		}
		manifest, err = catalogimport.Read(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid demo catalog:", err)
			return 1
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed database connection failed")
		return 1
	}
	pool, _ := db.DB()
	defer pool.Close()
	var result catalogimport.Result
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", catalogimport.LockID).Error; err != nil {
			return errors.New("cannot lock seed transaction")
		}
		if err := database.Seed(ctx, tx, name, fee); err != nil {
			return err
		}
		if demo {
			if err := bootstrap.Demo(ctx, tx, opts); err != nil {
				return errors.New("demo seed failed; check demo accounts and fixture identifiers")
			}
		}
		if full {
			var importErr error
			result, importErr = catalogimport.Run(ctx, tx, manifest, opts.AdminEmail, base, true)
			if importErr != nil {
				return fmt.Errorf("catalog seed failed: %w", importErr)
			}
		}
		if phase04 {
			if err := bootstrap.Phase04Demo(ctx, tx, opts); err != nil {
				return errors.New("Phase04 seed failed; ensure the demo cart is empty and fixture identifiers are unused")
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed rolled back:", err)
		return 1
	}
	if full {
		fmt.Printf("catalog: %d new products, %d existing SKUs skipped, %d new categories\n", result.Products, result.Skipped, result.Categories)
	}
	fmt.Println("store settings seeded without overwriting existing data")
	return 0
}

package cli

import (
	"context"
	"ecommerce.local/base/internal/catalogimport"
	"ecommerce.local/base/internal/database"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type importOptions struct {
	file, name, email, base string
	apply, offline          bool
}

func runImport(get func(string) string, o importOptions) int {
	m, err := catalogimport.Read(o.file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err = catalogimport.ValidateImageBase(o.base); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if o.offline {
		fmt.Printf("Validated %d products and %d categories with media checksums\n", len(m.Products), len(m.Categories))
		return 0
	}
	dsn := get("TEST_DATABASE_URL")
	if err = catalogimport.ValidateTarget(get("APP_ENV"), dsn, o.name); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "test database connection failed")
		return 1
	}
	pool, _ := db.DB()
	defer pool.Close()
	var actual string
	if err = db.Raw("SELECT current_database()").Scan(&actual).Error; err != nil || actual != o.name {
		fmt.Fprintln(os.Stderr, "connected database does not match --database")
		return 1
	}
	result, err := catalogimport.Run(ctx, db, m, o.email, o.base, o.apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalog import failed; no changes committed:", err)
		return 1
	}
	_ = json.NewEncoder(os.Stdout).Encode(result)
	return 0
}

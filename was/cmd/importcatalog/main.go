package main

import (
	"context"
	"ecommerce.local/base/internal/catalogimport"
	"ecommerce.local/base/internal/database"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() { os.Exit(run()) }
func run() int {
	file := flag.String("file", "../data/catalog/normalized/products.json", "catalog manifest")
	name := flag.String("database", "", "exact *_test database name")
	email := flag.String("admin-email", "", "existing active admin email")
	base := flag.String("image-base-url", "http://127.0.0.1:5173/catalog-demo", "public media base URL")
	apply := flag.Bool("apply", false, "apply import; default is read-only preview")
	offline := flag.Bool("validate-only", false, "validate catalog without a database")
	flag.Parse()
	m, err := catalogimport.Read(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err = catalogimport.ValidateImageBase(*base); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *offline {
		fmt.Printf("Validated %d products and %d categories with media checksums\n", len(m.Products), len(m.Categories))
		return 0
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if err = catalogimport.ValidateTarget(os.Getenv("APP_ENV"), dsn, *name); err != nil {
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
	if err = db.Raw("SELECT current_database()").Scan(&actual).Error; err != nil || actual != *name {
		fmt.Fprintln(os.Stderr, "connected database does not match --database")
		return 1
	}
	result, err := catalogimport.Run(ctx, db, m, *email, *base, *apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalog import failed; no changes committed:", err)
		return 1
	}
	_ = json.NewEncoder(os.Stdout).Encode(result)
	return 0
}

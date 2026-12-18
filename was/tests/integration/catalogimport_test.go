//go:build integration

package integration

import (
	"context"
	"ecommerce.local/base/internal/catalogimport"
	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/inventory"
	"testing"
)

func TestCatalogImportPreviewRepeatAndRollback(t *testing.T) {
	f := fixture(t)
	ctx := context.Background()
	m, err := catalogimport.Read("../../../data/catalog/normalized/products.json")
	if err != nil {
		t.Fatal(err)
	}
	m.Products = m.Products[:2]
	m.Products[0].Stock = 7
	m.Products[1].Stock = 0
	beforeUsers := count(t, f, "users", "true")
	beforeProducts := count(t, f, "products", "true")
	beforeOutbox := count(t, f, "outbox_events", "true")
	result, err := catalogimport.Run(ctx, f.DB, m, f.Admin.Email, "http://127.0.0.1:5173/catalog-demo", false)
	if err != nil || result.Products != 2 || result.Categories != len(m.Categories) {
		t.Fatalf("preview: %+v %v", result, err)
	}
	if count(t, f, "products", "true") != beforeProducts || count(t, f, "outbox_events", "true") != beforeOutbox {
		t.Fatal("preview wrote data")
	}
	// A conflicting later category must roll back earlier category creations.
	c := m.Categories[1]
	c.Name = "Conflicting name"
	if _, err := f.Catalog.SaveCategory(ctx, "", c); err != nil {
		t.Fatal(err)
	}
	if _, err := catalogimport.Run(ctx, f.DB, m, f.Admin.Email, "http://127.0.0.1:5173/catalog-demo", true); err == nil {
		t.Fatal("category conflict accepted")
	}
	if count(t, f, "categories", "slug='demo-ghe'") != 0 {
		t.Fatal("partial category import survived rollback")
	}
	if err := f.DB.Exec("DELETE FROM categories WHERE slug=?", c.Slug).Error; err != nil {
		t.Fatal(err)
	}
	result, err = catalogimport.Run(ctx, f.DB, m, f.Admin.Email, "http://127.0.0.1:5173/catalog-demo", true)
	if err != nil || result.Products != 2 {
		t.Fatalf("apply: %+v %v", result, err)
	}
	var p catalog.Product
	if err = f.DB.Where("sku=?", m.Products[0].SKU).Take(&p).Error; err != nil {
		t.Fatal(err)
	}
	if _, err = f.Inventory.Adjust(ctx, f.Admin.ID, "catalog-test-stock-change", inventory.Adjustment{ProductID: p.ID, Delta: -1, Reason: "Repeat import must preserve stock"}); err != nil {
		t.Fatal(err)
	}
	beforeLedger := count(t, f, "inventory_transactions", "true")
	beforeOutbox = count(t, f, "outbox_events", "true")
	result, err = catalogimport.Run(ctx, f.DB, m, f.Admin.Email, "http://127.0.0.1:9999/catalog-demo", true)
	if err != nil || result.Products != 0 || result.Skipped != 2 {
		t.Fatalf("repeat: %+v %v", result, err)
	}
	var stock inventory.Stock
	if err = f.DB.Where("product_id=?", p.ID).Take(&stock).Error; err != nil || stock.Quantity != 6 {
		t.Fatal("repeat import reset stock")
	}
	if count(t, f, "inventory_transactions", "true") != beforeLedger || count(t, f, "outbox_events", "true") != beforeOutbox || count(t, f, "users", "true") != beforeUsers {
		t.Fatal("repeat import modified unrelated data")
	}
	// Archived SKUs are also preserved.
	if err = f.DB.Exec("UPDATE products SET deleted_at=now() WHERE id=?", p.ID).Error; err != nil {
		t.Fatal(err)
	}
	result, err = catalogimport.Run(ctx, f.DB, m, f.Admin.Email, "http://127.0.0.1:5173/catalog-demo", true)
	if err != nil || result.Skipped != 2 {
		t.Fatal("archived SKU was recreated")
	}
	if _, err = catalogimport.Run(ctx, f.DB, m, f.Customer.Email, "http://127.0.0.1:5173/catalog-demo", true); err == nil {
		t.Fatal("customer was accepted as admin")
	}
}

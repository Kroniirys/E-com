//go:build integration

package integration

import (
	"context"
	"ecommerce.local/base/internal/platform/cache"
	"ecommerce.local/base/internal/worker"
	"github.com/google/uuid"
	"testing"
	"time"

	"ecommerce.local/base/internal/modules/admin"
	"ecommerce.local/base/internal/modules/coupons"
	"ecommerce.local/base/internal/modules/orders"
	"ecommerce.local/base/internal/modules/users"
)

func TestDiscovery(t *testing.T) {
	f := fixture(t)
	ctx := context.Background()
	first := stockProduct(t, f, 1, 8)
	second := stockProduct(t, f, 2, 8)
	f.Catalog.RecordView(ctx, first)
	ranking := cache.New(f.Limiter.Client, f.DSN)
	ranking.Prefix = f.Limiter.Prefix
	processor := worker.Processor{DB: f.DB, Cache: ranking}
	for _, sample := range []struct {
		id    string
		total int64
	}{{first, 3}, {second, 2}, {first, 1}, {second, 2}} {
		event := worker.Event{ID: uuid.NewString(), Type: "product.viewed", Version: 1, AggregateType: "product", AggregateID: sample.id, AggregateVersion: sample.total, OccurredAt: time.Now()}
		requireOK(t, processor.Process(ctx, "catalog", event))
	}
	if ids := ranking.Popular(ctx); len(ids) != 2 || ids[0] != first {
		t.Fatalf("view replay changed ranking: %v", ids)
	}
	for sort, want := range map[string]int{"trending": 1, "best_seller": 0, "created_at": 2} {
		list, err := f.Catalog.Products(ctx, users.Page{Number: 1, Size: 12, Sort: sort, Available: true, IDs: first + "," + second}, false)
		requireOK(t, err)
		if len(list.Items) != want || (sort == "trending" && list.Items[0].ID != first) {
			t.Fatalf("wrong ranking %s: %+v", sort, list)
		}
	}
	couponFixture(t, f, 3)
	service := coupons.New(f.DB)
	coupon, err := service.Save(ctx, f.Admin.ID, "", coupons.Input{Code: "PAIR", Campaign: "combo", Kind: "Percentage", Value: 10, ExpiresAt: time.Now().Add(time.Hour), UsageLimit: 3, Enabled: true})
	requireOK(t, err)
	offers, err := service.Offers(ctx)
	requireOK(t, err)
	if len(offers) != 1 || offers[0].Code != coupon.Code {
		t.Fatal("unexpected public offers")
	}
	u, a := buyer(t, f, 4)
	orderService := orders.New(f.DB, true)
	in := quote(t, f, u, a, first, "COD")
	if _, err = orderService.PreviewCoupon(ctx, u.ID, coupon.Code, in.CartVersion); err == nil {
		t.Fatal("single product passed combo validation")
	}
	in = quote(t, f, u, a, second, "COD")
	preview, err := orderService.PreviewCoupon(ctx, u.ID, coupon.Code, in.CartVersion)
	requireOK(t, err)
	if preview.DiscountMinor <= 0 {
		t.Fatal("missing combo discount")
	}

	in.CouponCode = coupon.Code
	in.QuoteHash = preview.QuoteHash
	key := uuid.NewString()
	for range 2 {
		_, err = orderService.Checkout(ctx, u.ID, key, in, "")
		requireOK(t, err)
	}
	dashboard, err := admin.New(f.DB).Get(ctx, admin.Range{})
	requireOK(t, err)
	if dashboard.CartSessions != 1 || dashboard.ConvertedCarts != 1 {
		t.Fatalf("wrong conversion counts: %+v", dashboard)
	}
}

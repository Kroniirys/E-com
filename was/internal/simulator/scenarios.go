package simulator

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"ecommerce.local/base/internal/modules/cart"
	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/coupons"
	"ecommerce.local/base/internal/modules/inventory"
	"ecommerce.local/base/internal/modules/notifications"
	"ecommerce.local/base/internal/modules/orders"
	"ecommerce.local/base/internal/modules/payments"
	"ecommerce.local/base/internal/modules/reviews"
	"ecommerce.local/base/internal/modules/users"
	"github.com/google/uuid"
)

func invariant(ok bool, stage string) error {
	if !ok {
		return &StepError{Stage: stage, Code: "INVARIANT_FAILED"}
	}
	return nil
}
func (r *Runner) browse(ctx context.Context, c *Client) error {
	if _, e := fetch[users.List[catalog.Product]](ctx, c, "catalog", "GET", "/api/v1/products?page_size=12&q="+url.QueryEscape("SIM-"+r.Fixture.RunID), nil, "", false, 200); e != nil {
		return e
	}
	if _, e := fetch[catalog.Product](ctx, c, "product", "GET", "/api/v1/products/"+c.Account.ProductID, nil, "", false, 200); e != nil {
		return e
	}
	return send(ctx, c, "public_reviews", "GET", "/api/v1/products/"+c.Account.ProductID+"/reviews", nil, "", false, 200)
}
func (r *Runner) stock(ctx context.Context, product string) (int64, error) {
	sku := ""
	for _, p := range r.Fixture.Products {
		if p.ID == product {
			sku = p.SKU
		}
	}
	if sku == "" {
		return 0, errors.New("fixture product missing")
	}
	// Inventory lists do not filter by q; locate the owned product by ID across bounded pages.
	for page := 1; page <= 100; page++ {
		out, e := fetch[users.List[inventory.Stock]](ctx, r.Admin, "stock", "GET", "/api/v1/admin/inventory?page_size=100&page="+strconv.Itoa(page), nil, "", true, 200)
		if e != nil {
			return 0, e
		}
		for _, item := range out.Items {
			if item.ProductID == product {
				return item.Quantity, nil
			}
		}
		if int64(page*100) >= out.Total {
			break
		}
	}
	return 0, &StepError{Stage: "stock_identity", Code: "FIXTURE_STOCK_NOT_FOUND"}

}
func (r *Runner) checkout(ctx context.Context, c *Client, method string, coupon bool) (orders.Order, int64, error) {
	var empty orders.Order
	before, e := r.stock(ctx, c.Account.ProductID)
	if e != nil {
		return empty, 0, e
	}
	if before < 10 {
		_, e = fetch[inventory.Stock](ctx, r.Admin, "restock", "POST", "/api/v1/admin/inventory/adjustments", inventory.Adjustment{ProductID: c.Account.ProductID, Delta: 40, Reason: "Simulation restock"}, uuid.NewString(), true, 200)
		if e != nil {
			return empty, 0, e
		}
		before += 40
	}
	if e = send(ctx, c, "clear_owned_cart", "DELETE", "/api/v1/cart", nil, "", true, 204); e != nil {
		return empty, 0, e
	}
	view, e := fetch[cart.View](ctx, c, "add_cart", "POST", "/api/v1/cart/items", map[string]any{"product_id": c.Account.ProductID, "quantity": 1}, "", true, 201)
	if e != nil {
		return empty, 0, e
	}
	if method == "Mock" && !view.MockPaymentsEnabled {
		return empty, 0, &StepError{Stage: "mock_payment", Code: "MOCK_PAYMENTS_DISABLED"}
	}
	input := orders.CheckoutInput{AddressID: c.Account.AddressID, CartVersion: view.Version, QuoteHash: view.QuoteHash, PaymentMethod: method}
	total := view.TotalMinor
	if coupon {
		preview, e := fetch[coupons.Preview](ctx, c, "coupon_preview", "POST", "/api/v1/coupons/validate", map[string]any{"code": r.Fixture.Coupon, "cart_version": view.Version}, "", true, 200)
		if e != nil {
			return empty, 0, e
		}
		if e = invariant(preview.DiscountMinor == 1000, "coupon_discount"); e != nil {
			return empty, 0, e
		}
		input.CouponCode = r.Fixture.Coupon
		input.QuoteHash = preview.QuoteHash
		total = preview.TotalMinor
	}
	key := uuid.NewString()
	order, e := fetch[orders.Order](ctx, c, "checkout", "POST", "/api/v1/orders", input, key, true, 201)
	if e != nil {
		return empty, 0, e
	}
	again, e := fetch[orders.Order](ctx, c, "checkout_replay", "POST", "/api/v1/orders", input, key, true, 201)
	if e != nil {
		return order, before, e
	}
	if e = invariant(order.ID == again.ID && users.ValidID(order.ID) && order.UserID == c.Account.ID && len(order.Items) == 1 && order.Items[0].ProductID == c.Account.ProductID && order.Items[0].Quantity == 1 && order.TotalMinor == total && order.Currency == "VND", "checkout_idempotency_and_total"); e != nil {
		return order, before, e
	}
	after, e := r.stock(ctx, c.Account.ProductID)
	if e != nil {
		return order, before, e
	}
	if e = invariant(after == before-1, "stock_deducted_once"); e != nil {
		return order, before, e
	}
	return order, before, nil
}
func (r *Runner) notify(ctx context.Context, c *Client, orderID string) error {
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		list, e := fetch[notifications.List](ctx, c, "notifications", "GET", "/api/v1/notifications?page_size=100", nil, "", true, 200)
		if e != nil {
			return e
		}
		for _, item := range list.Items {
			if item.OrderID == orderID && users.ValidID(item.ID) {
				if e = send(ctx, c, "notification_read", "POST", "/api/v1/notifications/"+item.ID+"/read", nil, "", true, 204); e != nil {
					return e
				}
				checked, e := fetch[notifications.List](ctx, c, "notification_read_check", "GET", "/api/v1/notifications?page_size=100", nil, "", true, 200)
				if e != nil {
					return e
				}
				for _, n := range checked.Items {
					if n.ID == item.ID {
						return invariant(n.ReadAt != nil, "notification_read_persisted")
					}
				}
				return &StepError{Stage: "notification_read", Code: "INVARIANT_FAILED"}
			}
		}
		if e = pause(ctx, 200*time.Millisecond); e != nil {
			return e
		}
	}
	return &StepError{Stage: "notification_worker", Code: "NOTIFICATION_TIMEOUT"}
}
func (r *Runner) cancel(ctx context.Context, c *Client) error {
	order, before, e := r.checkout(ctx, c, "COD", false)
	if e != nil {
		return e
	}
	result, e := fetch[orders.Order](ctx, c, "cancel", "POST", "/api/v1/orders/"+order.ID+"/cancel", nil, uuid.NewString(), true, 200)
	if e != nil {
		return e
	}
	after, e := r.stock(ctx, c.Account.ProductID)
	if e != nil {
		return e
	}
	if e = invariant(result.Status == "Cancelled" && after == before, "cancel_restored_stock"); e != nil {
		return e
	}
	return r.notify(ctx, c, order.ID)
}
func (r *Runner) deliver(ctx context.Context, c *Client, order orders.Order) error {
	states := []string{"Confirmed", "Processing", "Shipped", "Delivered"}
	if order.Status == "Confirmed" {
		states = states[1:]
	}
	for _, status := range states {
		var e error
		expectedID := order.ID
		order, e = fetch[orders.Order](ctx, r.Admin, "order_"+status, "PATCH", "/api/v1/admin/orders/"+order.ID+"/status", map[string]string{"status": status, "reason": "Interaction simulator"}, uuid.NewString(), true, 200)
		if e != nil {
			return e
		}
		if e = invariant(order.Status == status && order.ID == expectedID && order.UserID == c.Account.ID, "order_transition"); e != nil {
			return e
		}
	}
	if e := invariant(order.Payment.Status == "Paid", "delivered_payment"); e != nil {
		return e
	}
	visible, e := fetch[orders.Order](ctx, c, "delivered_order_read", "GET", "/api/v1/orders/"+order.ID, nil, "", true, 200)
	if e != nil {
		return e
	}
	if e = invariant(visible.ID == order.ID && visible.UserID == c.Account.ID && visible.Status == "Delivered", "delivered_owner_view"); e != nil {
		return e
	}
	if e = send(ctx, c, "order_list", "GET", "/api/v1/orders?page_size=5", nil, "", true, 200); e != nil {
		return e
	}
	if e = send(ctx, r.Admin, "admin_dashboard", "GET", "/api/v1/admin/dashboard", nil, "", true, 200); e != nil {
		return e
	}
	return r.notify(ctx, c, order.ID)
}
func (r *Runner) review(ctx context.Context, c *Client) error {
	eligibility, e := fetch[reviews.Eligibility](ctx, c, "review_eligibility", "GET", "/api/v1/products/"+c.Account.ProductID+"/review-eligibility", nil, "", true, 200)
	if e != nil {
		return e
	}
	var review reviews.Review
	if eligibility.Review != nil {
		review = *eligibility.Review
	} else {
		if e = invariant(eligibility.CanReview, "delivered_review_eligible"); e != nil {
			return e
		}
		review, e = fetch[reviews.Review](ctx, c, "create_review", "POST", "/api/v1/products/"+c.Account.ProductID+"/reviews", reviews.Input{Rating: 5, Content: "Simulation review from a delivered test purchase"}, "", true, 201)
		if e != nil {
			return e
		}
	}
	if e = invariant(users.ValidID(review.ID) && review.UserID == c.Account.ID && review.ProductID == c.Account.ProductID, "review_ownership"); e != nil {
		return e
	}
	for _, visibility := range []string{"Hidden", "Visible"} {
		_, e = fetch[reviews.AdminReview](ctx, r.Admin, "moderate_review", "PATCH", "/api/v1/admin/reviews/"+review.ID+"/moderation", map[string]string{"visibility": visibility, "reason": "Simulation moderation check"}, "", true, 200)
		if e != nil {
			return e
		}
		public, e := fetch[reviews.PublicList](ctx, c, "moderation_public_check", "GET", "/api/v1/products/"+c.Account.ProductID+"/reviews", nil, "", false, 200)
		if e != nil {
			return e
		}
		found := false
		for _, item := range public.Items {
			if item.ID == review.ID {
				found = true
			}
		}
		if e = invariant(found == (visibility == "Visible"), "review_visibility"); e != nil {
			return e
		}
	}
	return nil
}
func (r *Runner) codDelivery(ctx context.Context, c *Client) error {
	order, _, e := r.checkout(ctx, c, "COD", true)
	if e != nil {
		return e
	}
	if e = r.deliver(ctx, c, order); e != nil {
		return e
	}
	return r.review(ctx, c)
}
func (r *Runner) mock(ctx context.Context, c *Client) error {
	order, _, e := r.checkout(ctx, c, "Mock", false)
	if e != nil {
		return e
	}
	expectedID := order.ID
	for _, result := range []string{"Failure", "Success"} {
		attempt, e := fetch[payments.Attempt](ctx, c, "mock_attempt", "POST", "/api/v1/orders/"+order.ID+"/payment-attempts", nil, uuid.NewString(), true, 201)
		if e != nil {
			return e
		}
		if e = invariant(users.ValidID(attempt.ID), "payment_attempt_identity"); e != nil {
			return e
		}
		order, e = fetch[orders.Order](ctx, c, "mock_"+result, "POST", "/api/v1/payment-attempts/"+attempt.ID+"/simulate", map[string]string{"result": result, "failure_code": "SIM_DECLINED"}, uuid.NewString(), true, 200)
		if e != nil {
			return e
		}
		if result == "Failure" {
			if e = invariant(order.ID == expectedID && order.UserID == c.Account.ID && order.Status == "Pending" && order.Payment.Status == "Pending", "mock_failure_retryable"); e != nil {
				return e
			}
		} else {
			if e = invariant(order.ID == expectedID && order.UserID == c.Account.ID && order.Status == "Confirmed" && order.Payment.Status == "Paid", "mock_payment_paid"); e != nil {
				return e
			}
		}
	}
	return r.deliver(ctx, c, order)
}
func (r *Runner) negative(ctx context.Context, c *Client) error {
	for _, test := range []struct {
		stage, method, path string
		body                any
		auth                bool
		status              int
		code                string
	}{
		{"guest_admin", "GET", "/api/v1/admin/dashboard", nil, false, 401, "UNAUTHORIZED"},
		{"customer_admin", "GET", "/api/v1/admin/dashboard", nil, true, 403, "FORBIDDEN"},
		{"invalid_quantity", "POST", "/api/v1/cart/items", map[string]any{"product_id": c.Account.ProductID, "quantity": 0}, true, 400, "INVALID_INPUT"},
		{"out_of_stock", "POST", "/api/v1/cart/items", map[string]any{"product_id": r.Fixture.EmptyProductID, "quantity": 1}, true, 409, "INSUFFICIENT_STOCK"},
	} {
		out, e := c.Call(ctx, test.method, test.path, test.body, "", test.auth)
		if e != nil {
			return e
		}
		if out.Status != test.status || out.Code != test.code {
			return &StepError{Stage: test.stage, Status: out.Status, Code: "UNEXPECTED_ERROR_RESPONSE", RequestID: out.RequestID}
		}
		r.Report.negative()
	}
	return nil
}

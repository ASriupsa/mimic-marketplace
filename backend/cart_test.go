package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// shopFixture is a seller with one offer (of Hades, on Steam, Global) and a
// chosen number of keys, made for one test and deleted after it. Tests buy
// these keys, never the demo data's.
type shopFixture struct {
	t       *testing.T
	pool    *pgxpool.Pool
	prefix  string // starts every name this fixture creates, so cleanup finds them
	offerID int64
}

func newShopFixture(t *testing.T, pool *pgxpool.Pool, keys int) *shopFixture {
	t.Helper()
	ctx := context.Background()
	fx := &shopFixture{t: t, pool: pool, prefix: fmt.Sprintf("test-%d", time.Now().UnixNano())}

	var sellerID int64
	must(t, pool.QueryRow(ctx,
		`INSERT INTO sellers (slug, name, rating) VALUES ($1, 'Test Seller', 4.0) RETURNING id`,
		fx.prefix).Scan(&sellerID))
	must(t, pool.QueryRow(ctx, `
		INSERT INTO offers (product_id, seller_id, platform_id, region_id, price_cents)
		SELECT p.id, $1, pl.id, r.id, 1500
		FROM products p, platforms pl, regions r
		WHERE p.slug = 'hades' AND pl.slug = 'steam' AND r.slug = 'global'
		RETURNING id`, sellerID).Scan(&fx.offerID))
	_, err := pool.Exec(ctx, `
		INSERT INTO keys (offer_id, code)
		SELECT $1, $2 || '-' || n FROM generate_series(1, $3::int) AS n`,
		fx.offerID, fx.prefix, keys)
	must(t, err)

	// One cleanup, in foreign-key order: rows that point at others go first.
	// Each statement gets only the argument it uses: PostgreSQL refuses a
	// parameter that the statement does not mention.
	t.Cleanup(func() {
		for _, step := range []struct {
			sql string
			arg any
		}{
			{`DELETE FROM order_items WHERE offer_id = $1`, fx.offerID},
			{`DELETE FROM orders WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1 || '%')`, fx.prefix},
			{`DELETE FROM cart_items WHERE offer_id = $1`, fx.offerID},
			{`DELETE FROM users WHERE email LIKE $1 || '%'`, fx.prefix}, // carts and sessions go with them
			{`DELETE FROM keys WHERE offer_id = $1`, fx.offerID},
			{`DELETE FROM offers WHERE id = $1`, fx.offerID},
			{`DELETE FROM sellers WHERE slug = $1`, fx.prefix},
		} {
			if _, err := pool.Exec(ctx, step.sql, step.arg); err != nil {
				t.Errorf("cleanup %q: %v", step.sql, err)
			}
		}
	})
	return fx
}

// email returns an address this fixture will clean up.
func (fx *shopFixture) email(name string) string {
	return fx.prefix + "-" + name + "@example.com"
}

// keyCount counts the fixture offer's keys with the given status.
func (fx *shopFixture) keyCount(status string) int {
	var n int
	must(fx.t, fx.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM keys WHERE offer_id = $1 AND status = $2`, fx.offerID, status).Scan(&n))
	return n
}

// userWithCart creates a user straight in the database (no password needed:
// checkout is called directly) with `quantity` of the fixture offer in their cart.
func (fx *shopFixture) userWithCart(name string, quantity int) int64 {
	ctx := context.Background()
	var userID, cartID int64
	must(fx.t, fx.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, 'unused') RETURNING id`, fx.email(name)).Scan(&userID))
	must(fx.t, fx.pool.QueryRow(ctx, userCartSQL, userID).Scan(&cartID))
	_, err := fx.pool.Exec(ctx,
		`INSERT INTO cart_items (cart_id, offer_id, quantity) VALUES ($1, $2, $3)`, cartID, fx.offerID, quantity)
	must(fx.t, err)
	return userID
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// send makes a request with an optional JSON body and Idempotency-Key header.
func (c *testClient) send(method, path, body, idempotencyKey string) *http.Response {
	c.t.Helper()
	req, err := http.NewRequest(method, c.url+path, strings.NewReader(body))
	must(c.t, err)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	res, err := c.http.Do(req)
	must(c.t, err)
	return res
}

// decodeBody reads a JSON response into a new T and closes it. [T any] makes
// this a generic function: the caller picks T, e.g. decodeBody[order](t, res).
func decodeBody[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	defer res.Body.Close()
	var v T
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatalf("decode %s: %v", res.Request.URL.Path, err)
	}
	return v
}

// TestCheckoutFlow follows a buyer through the HTTP API, from an anonymous
// cart to keys in their order history. Needs TEST_DATABASE_URL (see testPool).
func TestCheckoutFlow(t *testing.T) {
	c := newTestClient(t)
	fx := newShopFixture(t, c.pool, 3)
	item := fmt.Sprintf("/api/cart/items/%d", fx.offerID)

	// Signed out: the cart works, but checkout does not.
	cart := decodeBody[cartResponse](t, c.send("PUT", item, `{"quantity": 2}`, ""))
	if cart.Count != 2 || cart.TotalCents != 3000 {
		t.Fatalf("anonymous cart = %d keys, %d cents; want 2 keys, 3000", cart.Count, cart.TotalCents)
	}
	expectStatus(t, "more than in stock", c.send("PUT", item, `{"quantity": 4}`, ""), http.StatusConflict)
	expectStatus(t, "checkout signed out", c.send("POST", "/api/checkout", `{"payment_method": "test_card"}`, "a1"), http.StatusUnauthorized)

	// Signing up keeps what was in the cart.
	expectStatus(t, "sign-up", c.post("/api/auth/signup",
		fmt.Sprintf(`{"email": %q, "password": "long enough"}`, fx.email("buyer"))), http.StatusCreated)
	if cart := decodeBody[cartResponse](t, c.send("GET", "/api/cart", "", "")); cart.Count != 2 {
		t.Fatalf("after sign-up the cart has %d keys; want the 2 added before", cart.Count)
	}

	// Paying gives two keys and empties the cart.
	res := c.send("POST", "/api/checkout", `{"payment_method": "test_card"}`, "attempt-1")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("checkout: status %d", res.StatusCode)
	}
	paid := decodeBody[order](t, res)
	if paid.Status != "paid" || len(paid.Items) != 2 || paid.Items[0].KeyCode == nil || paid.Items[1].KeyCode == nil {
		t.Fatalf("checkout gave %+v; want a paid order with 2 keys", paid)
	}
	if n := fx.keyCount("sold"); n != 2 {
		t.Errorf("%d keys sold; want 2", n)
	}
	if cart := decodeBody[cartResponse](t, c.send("GET", "/api/cart", "", "")); cart.Count != 0 {
		t.Errorf("cart after paying has %d keys; want 0", cart.Count)
	}

	// The same request again (a double click, a retry) returns the same order.
	again := decodeBody[order](t, c.send("POST", "/api/checkout", `{"payment_method": "test_card"}`, "attempt-1"))
	if again.ID != paid.ID {
		t.Errorf("repeated checkout gave order %d; want the same order %d", again.ID, paid.ID)
	}

	// A declined payment releases the key it reserved.
	decodeBody[cartResponse](t, c.send("PUT", item, `{"quantity": 1}`, ""))
	expectStatus(t, "declined payment", c.send("POST", "/api/checkout", `{"payment_method": "test_declined"}`, "attempt-2"), http.StatusPaymentRequired)
	if n := fx.keyCount("available"); n != 1 {
		t.Errorf("%d keys available after a declined payment; want 1 (it was released)", n)
	}

	// History: newest first, keys only on the paid order.
	orders := decodeBody[[]order](t, c.send("GET", "/api/orders", "", ""))
	if len(orders) != 2 || orders[0].Status != "failed" || orders[1].ID != paid.ID {
		t.Fatalf("orders = %+v; want the failed order, then the paid one", orders)
	}
	if orders[0].Items[0].KeyCode != nil {
		t.Error("a failed order shows a key")
	}

	// Another user cannot see this order.
	expectStatus(t, "sign-out", c.post("/api/auth/signout", ""), http.StatusNoContent)
	expectStatus(t, "second sign-up", c.post("/api/auth/signup",
		fmt.Sprintf(`{"email": %q, "password": "long enough"}`, fx.email("other"))), http.StatusCreated)
	expectStatus(t, "someone else's order", c.send("GET", fmt.Sprintf("/api/orders/%d", paid.ID), "", ""), http.StatusNotFound)
}

// TestCheckoutLastKey: two buyers check out the offer's only key at the same
// moment. Exactly one must get it; the other must be told it is sold out.
func TestCheckoutLastKey(t *testing.T) {
	pool := testPool(t)
	fx := newShopFixture(t, pool, 1)
	buyers := []int64{fx.userWithCart("a", 1), fx.userWithCart("b", 1)}

	errs := make([]error, len(buyers))
	var wg sync.WaitGroup
	for i, userID := range buyers {
		// wg.Go runs the function in a new goroutine, concurrently with the
		// other buyer's, and wg.Wait below waits for both to finish.
		wg.Go(func() {
			_, errs[i] = checkout(context.Background(), pool, simulatedPayments{}, userID, "buy-last-key", "test_card")
		})
	}
	wg.Wait()

	succeeded, soldOut := 0, 0
	for _, err := range errs {
		var stockErr outOfStockError
		switch {
		case err == nil:
			succeeded++
		case errors.As(err, &stockErr):
			soldOut++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 || soldOut != 1 {
		t.Errorf("%d bought and %d were told sold out; want exactly 1 and 1", succeeded, soldOut)
	}
	if n := fx.keyCount("sold"); n != 1 {
		t.Errorf("%d keys sold; want 1", n)
	}
}

// TestStaleReservationsReleased: a checkout that reserved keys and never
// finished (stage 1 only) gives them back once it is older than the timeout.
func TestStaleReservationsReleased(t *testing.T) {
	ctx := context.Background()
	pool := testPool(t)
	fx := newShopFixture(t, pool, 2)
	userID := fx.userWithCart("abandoned", 2)

	res, err := reserveOrder(ctx, pool, userID, "abandoned")
	must(t, err)
	if n := fx.keyCount("reserved"); n != 2 {
		t.Fatalf("%d keys reserved; want 2", n)
	}

	// A fresh reservation must survive the clean-up...
	must(t, releaseStaleReservations(ctx, pool))
	if n := fx.keyCount("reserved"); n != 2 {
		t.Fatalf("a fresh reservation was released: %d keys still reserved; want 2", n)
	}

	// ...and an old one must not.
	_, err = pool.Exec(ctx, `UPDATE orders SET created_at = now() - interval '1 hour' WHERE id = $1`, res.OrderID)
	must(t, err)
	must(t, releaseStaleReservations(ctx, pool))
	if n := fx.keyCount("available"); n != 2 {
		t.Errorf("%d keys available after the timeout; want 2", n)
	}
	var status string
	must(t, pool.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, res.OrderID).Scan(&status))
	if status != "expired" {
		t.Errorf("order status = %q; want expired", status)
	}
}

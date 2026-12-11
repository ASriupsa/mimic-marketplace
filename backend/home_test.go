package main

import (
	"context"
	"net/http"
	"testing"
)

// homeBlockJSON reads either block type: fields the block does not have stay empty.
type homeBlockJSON struct {
	Type    string        `json:"type"`
	Title   string        `json:"title"`
	Product *homeProduct  `json:"product"`
	Items   []homeProduct `json:"items"`
}

func TestHomeBlocks(t *testing.T) {
	c := newTestClient(t)
	res := c.send("GET", "/api/home", "", "")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("home: status %d, want 200", res.StatusCode)
	}
	home := decodeBody[struct {
		Blocks []homeBlockJSON `json:"blocks"`
	}](t, res)

	// The default layout from migration 0005, in position order.
	var titles []string
	for _, b := range home.Blocks {
		titles = append(titles, b.Title)
	}
	want := []string{"Baldur's Gate 3", "Best sellers", "Deals", "New releases"}
	if len(titles) != len(want) {
		t.Fatalf("blocks = %q, want %q", titles, want)
	}
	for i := range want {
		if titles[i] != want[i] {
			t.Fatalf("blocks = %q, want %q", titles, want)
		}
	}

	banner := home.Blocks[0]
	if banner.Type != "banner" || banner.Product == nil || banner.Product.Slug != "baldurs-gate-3" {
		t.Errorf("first block = %+v, want the Baldur's Gate 3 banner", banner)
	}

	deals := home.Blocks[2]
	if deals.Type != "products" || len(deals.Items) == 0 {
		t.Fatalf("deals block = %+v, want a non-empty products block", deals)
	}
	previous := 100
	for _, item := range deals.Items {
		switch {
		case item.DiscountPercent == nil:
			t.Errorf("deal %s has no discount", item.Slug)
		case *item.DiscountPercent < minDealPercent:
			t.Errorf("deal %s: %d%% is below the %d%% minimum", item.Slug, *item.DiscountPercent, minDealPercent)
		case *item.DiscountPercent > previous:
			t.Errorf("deals are not sorted by discount: %s has %d%% after %d%%", item.Slug, *item.DiscountPercent, previous)
		default:
			previous = *item.DiscountPercent
		}
	}
}

// A game that has just sold more keys than any other heads the best sellers.
func TestBestSellersCountsSales(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// The most keys any game has sold in the window, so the test outsells it
	// whatever else the database holds.
	var most int
	must(t, pool.QueryRow(ctx, `
		SELECT coalesce(max(n), 0) FROM (
		    SELECT count(*) AS n
		    FROM order_items oi
		    JOIN orders ord ON ord.id = oi.order_id
		    JOIN offers o   ON o.id = oi.offer_id
		    WHERE ord.status = 'paid' AND ord.paid_at > now() - interval '30 days'
		    GROUP BY o.product_id
		) s`).Scan(&most))

	// Sell most+1 keys of the fixture's Hades offer, written straight to the
	// tables: this test is about ranking, and checkout has tests of its own.
	// The fixture keeps two keys unsold, so Hades still has something for sale.
	fx := newShopFixture(t, pool, most+3)
	var userID, orderID int64
	must(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, 'unused') RETURNING id`, fx.email("buyer")).Scan(&userID))
	must(t, pool.QueryRow(ctx, `
		INSERT INTO orders (user_id, status, total_cents, idempotency_key, paid_at)
		VALUES ($1, 'paid', $2, 'test', now()) RETURNING id`, userID, 1500*(most+1)).Scan(&orderID))
	_, err := pool.Exec(ctx, `
		WITH sold AS (
		    UPDATE keys SET status = 'sold'
		    WHERE id IN (SELECT id FROM keys WHERE offer_id = $1 ORDER BY id LIMIT $3)
		    RETURNING id, offer_id
		)
		INSERT INTO order_items (order_id, offer_id, key_id, price_cents)
		SELECT $2, offer_id, id, 1500 FROM sold`, fx.offerID, orderID, most+1)
	must(t, err)

	block, err := blockSources["best_sellers"](ctx, pool, homeBlockRow{Title: "Best sellers", Settings: []byte(`{"limit": 3}`)})
	must(t, err)
	row, ok := block.(productsBlock) // a type assertion: "this any holds a productsBlock"
	if !ok || len(row.Items) == 0 {
		t.Fatalf("best sellers = %+v, want a products block", block)
	}
	if row.Items[0].Slug != "hades" {
		t.Errorf("first best seller = %s, want hades", row.Items[0].Slug)
	}
	if len(row.Items) != 3 {
		t.Errorf("got %d best sellers, want the limit of 3", len(row.Items))
	}
}

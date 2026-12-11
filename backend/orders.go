package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- Order history: a user's orders, with the keys of paid ones ----

type order struct {
	ID         int64       `db:"id" json:"id"`
	Status     string      `db:"status" json:"status"` // pending, paid, failed, expired
	TotalCents int         `db:"total_cents" json:"total_cents"`
	CreatedAt  time.Time   `db:"created_at" json:"created_at"` // sent as "2026-12-11T14:03:00Z"
	Items      []orderItem `db:"-" json:"items"`
}

// orderItem is one delivered key (or, for an unpaid order, one attempted line).
type orderItem struct {
	OrderID      int64  `db:"order_id" json:"-"` // json:"-": used to group, never sent
	ProductSlug  string `db:"product_slug" json:"product_slug"`
	ProductName  string `db:"product_name" json:"product_name"`
	PlatformName string `db:"platform_name" json:"platform_name"`
	RegionName   string `db:"region_name" json:"region_name"`
	SellerName   string `db:"seller_name" json:"seller_name"`
	PriceCents   int    `db:"price_cents" json:"price_cents"`
	// The activation code: a pointer so it can be null, which it is for every
	// order that is not paid.
	KeyCode *string `db:"key_code" json:"key_code"`
}

var errOrderNotFound = errors.New("order not found")

// ordersSQL lists the user's orders, or with $2 > 0 only order $2. The user_id
// condition is always there: an order of someone else's is simply not found.
const ordersSQL = `
SELECT id, status, total_cents, created_at
FROM orders
WHERE user_id = $1 AND ($2::bigint = 0 OR id = $2)
ORDER BY created_at DESC, id DESC`

// The CASE shows a key only for a paid order, in the query itself, so no code
// path can send the key of an unpaid one. ANY($1) matches any id in the array.
const orderItemsSQL = `
SELECT oi.order_id, p.slug AS product_slug, p.name AS product_name,
       pl.name AS platform_name, r.name AS region_name, s.name AS seller_name,
       oi.price_cents,
       CASE WHEN o.status = 'paid' THEN k.code END AS key_code
FROM order_items oi
JOIN orders o     ON o.id = oi.order_id
JOIN offers f     ON f.id = oi.offer_id
JOIN products p   ON p.id = f.product_id
JOIN sellers s    ON s.id = f.seller_id
JOIN platforms pl ON pl.id = f.platform_id
JOIN regions r    ON r.id = f.region_id
LEFT JOIN keys k  ON k.id = oi.key_id -- LEFT: released lines have no key
WHERE oi.order_id = ANY($1)
ORDER BY oi.id`

// loadOrders runs both queries: the orders, then all their items at once
// (one query for every order, rather than one per order).
func loadOrders(ctx context.Context, pool *pgxpool.Pool, userID, orderID int64) ([]order, error) {
	rows, err := pool.Query(ctx, ordersSQL, userID, orderID)
	if err != nil {
		return nil, err
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[order])
	if err != nil || len(orders) == 0 {
		return orders, err
	}

	// A map from order id to the order's position in the slice, to put each
	// item under its order. make creates an empty map.
	ids := make([]int64, len(orders))
	index := make(map[int64]int, len(orders))
	for i := range orders {
		ids[i] = orders[i].ID
		index[orders[i].ID] = i
		orders[i].Items = []orderItem{}
	}

	rows, err = pool.Query(ctx, orderItemsSQL, ids)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[orderItem])
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		i := index[it.OrderID]
		orders[i].Items = append(orders[i].Items, it) // append adds to the end of a slice
	}
	return orders, nil
}

func getOrder(ctx context.Context, pool *pgxpool.Pool, userID, orderID int64) (order, error) {
	orders, err := loadOrders(ctx, pool, userID, orderID)
	if err != nil {
		return order{}, err
	}
	if len(orders) == 0 {
		return order{}, errOrderNotFound
	}
	return orders[0], nil
}

func ordersHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := requireUser(w, r, pool)
		if !ok {
			return
		}
		orders, err := loadOrders(r.Context(), pool, u.ID, 0)
		if err != nil {
			log.Printf("orders for user %d: %v", u.ID, err)
			writeError(w, http.StatusInternalServerError, "could not load your orders")
			return
		}
		writeJSON(w, http.StatusOK, orders)
	}
}

func orderHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := requireUser(w, r, pool)
		if !ok {
			return
		}
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusNotFound, "no such order")
			return
		}
		o, err := getOrder(r.Context(), pool, u.ID, id)
		if errors.Is(err, errOrderNotFound) {
			// 404 also for another user's order: "forbidden" would confirm it exists.
			writeError(w, http.StatusNotFound, "no such order")
			return
		}
		if err != nil {
			log.Printf("order %d: %v", id, err)
			writeError(w, http.StatusInternalServerError, "could not load the order")
			return
		}
		writeJSON(w, http.StatusOK, o)
	}
}

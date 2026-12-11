package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"eneba-marketplace/backend/internal/database"
)

// ---- The cart: kept on the server, for signed-in users and anonymous visitors ----

const (
	cartCookieName = "cart"
	cartLifetime   = 30 * 24 * time.Hour
	maxQuantity    = 10 // per offer, matching the CHECK on cart_items.quantity
)

// cartItem is one line of the cart as the cart page shows it.
type cartItem struct {
	OfferID      int64  `db:"offer_id" json:"offer_id"`
	Quantity     int    `db:"quantity" json:"quantity"`
	PriceCents   int    `db:"price_cents" json:"price_cents"` // the offer's current price
	Stock        int    `db:"stock" json:"stock"`             // 0 if it sold out after being added
	ProductSlug  string `db:"product_slug" json:"product_slug"`
	ProductName  string `db:"product_name" json:"product_name"`
	SellerName   string `db:"seller_name" json:"seller_name"`
	PlatformName string `db:"platform_name" json:"platform_name"`
	RegionName   string `db:"region_name" json:"region_name"`
}

type cartResponse struct {
	Items      []cartItem `json:"items"`
	TotalCents int        `json:"total_cents"`
	Count      int        `json:"count"` // number of keys, for the header's cart badge
}

// Stock is a subquery rather than a JOIN (unlike the product page), because a
// line must stay in the cart even when its offer has sold out: the page then
// shows it as unavailable instead of it silently disappearing.
const cartItemsSQL = `
SELECT ci.offer_id, ci.quantity, o.price_cents,
       (SELECT count(*) FROM keys k WHERE k.offer_id = o.id AND k.status = 'available') AS stock,
       p.slug AS product_slug, p.name AS product_name, s.name AS seller_name,
       pl.name AS platform_name, r.name AS region_name
FROM cart_items ci
JOIN offers o     ON o.id = ci.offer_id
JOIN products p   ON p.id = o.product_id
JOIN sellers s    ON s.id = o.seller_id
JOIN platforms pl ON pl.id = o.platform_id
JOIN regions r    ON r.id = o.region_id
WHERE ci.cart_id = $1
ORDER BY p.name, o.id`

// userCartSQL returns the user's cart id, creating the cart on first use.
// ON CONFLICT ... DO UPDATE changes nothing real; it is there because
// DO NOTHING would make RETURNING give no row when the cart already exists.
const userCartSQL = `
INSERT INTO carts (user_id) VALUES ($1)
ON CONFLICT (user_id) DO UPDATE SET user_id = excluded.user_id
RETURNING id`

// findCart returns the id of the cart this request uses, or 0 if there is none
// yet. Reading the cart never creates one.
func findCart(ctx context.Context, pool *pgxpool.Pool, r *http.Request) (int64, error) {
	var id int64
	u, err := currentUser(ctx, pool, r)
	switch {
	case err == nil:
		err = pool.QueryRow(ctx, `SELECT id FROM carts WHERE user_id = $1`, u.ID).Scan(&id)
	case errors.Is(err, errNotSignedIn):
		c, cookieErr := r.Cookie(cartCookieName)
		if cookieErr != nil {
			return 0, nil // a visitor who never added anything
		}
		err = pool.QueryRow(ctx, `SELECT id FROM carts WHERE token_hash = $1`, hashToken(c.Value)).Scan(&id)
	default:
		return 0, err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// getOrCreateCart is findCart for writes: it creates the cart if needed, and for
// an anonymous visitor sets the cookie that identifies it.
func getOrCreateCart(ctx context.Context, pool *pgxpool.Pool, w http.ResponseWriter, r *http.Request) (int64, error) {
	u, err := currentUser(ctx, pool, r)
	if err == nil {
		var id int64
		err := pool.QueryRow(ctx, userCartSQL, u.ID).Scan(&id)
		return id, err
	}
	if !errors.Is(err, errNotSignedIn) {
		return 0, err
	}

	id, err := findCart(ctx, pool, r)
	if err != nil || id != 0 {
		return id, err
	}
	token := rand.Text()
	err = pool.QueryRow(ctx, `INSERT INTO carts (token_hash) VALUES ($1) RETURNING id`, hashToken(token)).Scan(&id)
	if err != nil {
		return 0, err
	}
	http.SetCookie(w, appCookie(r, cartCookieName, token, time.Now().Add(cartLifetime)))
	return id, nil
}

// loadCart reads a cart's lines and adds up the total. Cart id 0 is the empty cart.
func loadCart(ctx context.Context, pool *pgxpool.Pool, cartID int64) (cartResponse, error) {
	cart := cartResponse{Items: []cartItem{}}
	if cartID == 0 {
		return cart, nil
	}
	rows, err := pool.Query(ctx, cartItemsSQL, cartID)
	if err != nil {
		return cart, err
	}
	cart.Items, err = pgx.CollectRows(rows, pgx.RowToStructByName[cartItem])
	if err != nil {
		return cart, err
	}
	// range over a slice gives index and element; _ discards the index.
	for _, item := range cart.Items {
		cart.TotalCents += item.PriceCents * item.Quantity
		cart.Count += item.Quantity
	}
	return cart, nil
}

func cartHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cartID, err := findCart(r.Context(), pool, r)
		if err == nil {
			var cart cartResponse
			if cart, err = loadCart(r.Context(), pool, cartID); err == nil {
				writeJSON(w, http.StatusOK, cart)
				return
			}
		}
		log.Printf("cart: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load the cart")
	}
}

// setCartItemHandler is PUT /api/cart/items/{offerID} with {"quantity": n}.
// It sets the quantity rather than adding to it, so sending the same request
// twice (a retry, a double click) leaves the same cart. Quantity 0 removes the line.
// It answers with the whole cart, so the page can show it without a second request.
func setCartItemHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		// ParseInt(text, base 10, 64-bit) turns the path segment into a number.
		offerID, err := strconv.ParseInt(r.PathValue("offerID"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "offer id must be a number")
			return
		}
		var in struct {
			Quantity int `json:"quantity"`
		}
		if err := readJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if in.Quantity < 0 || in.Quantity > maxQuantity {
			writeError(w, http.StatusBadRequest, "quantity must be 0 to 10")
			return
		}

		cartID, err := setCartItem(ctx, pool, w, r, offerID, in.Quantity)
		var stockErr outOfStockError
		switch {
		case errors.Is(err, errNoSuchOffer):
			writeError(w, http.StatusNotFound, "no offer with that id")
			return
		case errors.As(err, &stockErr):
			writeError(w, http.StatusConflict, stockErr.Error())
			return
		case err != nil:
			log.Printf("set cart item: %v", err)
			writeError(w, http.StatusInternalServerError, "could not update the cart")
			return
		}

		cart, err := loadCart(ctx, pool, cartID)
		if err != nil {
			log.Printf("set cart item: load: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load the cart")
			return
		}
		writeJSON(w, http.StatusOK, cart)
	}
}

var errNoSuchOffer = errors.New("no such offer")

// outOfStockError is an error type rather than a single error value, because
// it carries how many keys are left; its message is shown to the buyer.
type outOfStockError struct {
	Name      string // what ran out, e.g. "Hades", or "this offer"
	Available int
}

// Error makes outOfStockError satisfy Go's error interface (see payment.go).
func (e outOfStockError) Error() string {
	if e.Available == 0 {
		return e.Name + " is sold out"
	}
	// strconv.Itoa turns an int into its decimal text.
	return "only " + strconv.Itoa(e.Available) + " left of " + e.Name
}

// setCartItem applies the change and returns the cart's id (0 if the visitor
// has no cart and asked to remove something).
func setCartItem(ctx context.Context, pool *pgxpool.Pool, w http.ResponseWriter, r *http.Request, offerID int64, quantity int) (int64, error) {
	if quantity == 0 {
		cartID, err := findCart(ctx, pool, r)
		if err != nil || cartID == 0 {
			return cartID, err
		}
		_, err = pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1 AND offer_id = $2`, cartID, offerID)
		return cartID, err
	}

	// Refuse more than is in stock now. Checkout checks again, because stock
	// can drop between adding to the cart and paying.
	var available int
	err := pool.QueryRow(ctx, `
		SELECT count(k.id) FROM offers o
		LEFT JOIN keys k ON k.offer_id = o.id AND k.status = 'available'
		WHERE o.id = $1
		GROUP BY o.id`, offerID).Scan(&available)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errNoSuchOffer
	}
	if err != nil {
		return 0, err
	}
	if quantity > available {
		return 0, outOfStockError{Name: "this offer", Available: available}
	}

	cartID, err := getOrCreateCart(ctx, pool, w, r)
	if err != nil {
		return 0, err
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO cart_items (cart_id, offer_id, quantity) VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, offer_id) DO UPDATE SET quantity = excluded.quantity`,
		cartID, offerID, quantity)
	return cartID, err
}

// mergeAnonymousCart runs right after sign-in: the items this browser added
// while signed out move into the user's cart, and the anonymous cart is
// deleted. Quantities of an offer in both carts are added (at most 10).
// One transaction, so a failure halfway cannot lose or duplicate items.
func mergeAnonymousCart(ctx context.Context, pool *pgxpool.Pool, w http.ResponseWriter, r *http.Request, userID int64) error {
	c, err := r.Cookie(cartCookieName)
	if err != nil {
		return nil // nothing was added while signed out
	}
	err = database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		var anonID, userCartID int64
		err := tx.QueryRow(ctx, `SELECT id FROM carts WHERE token_hash = $1`, hashToken(c.Value)).Scan(&anonID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // the cookie points at a cart that no longer exists
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, userCartSQL, userID).Scan(&userCartID); err != nil {
			return err
		}
		// excluded is the row that failed to insert; cart_items is the existing one.
		_, err = tx.Exec(ctx, `
			INSERT INTO cart_items (cart_id, offer_id, quantity)
			SELECT $1, offer_id, quantity FROM cart_items WHERE cart_id = $2
			ON CONFLICT (cart_id, offer_id)
			DO UPDATE SET quantity = least(10, cart_items.quantity + excluded.quantity)`,
			userCartID, anonID)
		if err != nil {
			return err
		}
		// ON DELETE CASCADE removes the anonymous cart's items with it.
		_, err = tx.Exec(ctx, `DELETE FROM carts WHERE id = $1`, anonID)
		return err
	})
	if err != nil {
		return err
	}
	http.SetCookie(w, appCookie(r, cartCookieName, "", time.Unix(0, 0)))
	return nil
}

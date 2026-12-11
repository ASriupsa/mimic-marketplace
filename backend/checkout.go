package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"eneba-marketplace/backend/internal/database"
)

// ---- Checkout: reserve keys, charge, then sell or release the keys ----

// A pending order older than this is treated as abandoned (the server died
// mid-checkout, say) and its keys go back on sale. Far longer than any payment takes.
const reservationTimeout = 15 * time.Minute

var (
	errCartEmpty       = errors.New("your cart is empty")
	errOrderInProgress = errors.New("this payment is still being processed")
	errCheckoutExpired = errors.New("this checkout expired; please start again")
	// The order was paid, but its reservation had already expired. Cannot
	// happen with the instant simulated provider; with a real one it would
	// need a refund, so it is logged loudly.
	errReservationLost = errors.New("reservation expired during payment")
)

// reservation is what stage 1 hands to stages 2 and 3.
type reservation struct {
	OrderID    int64
	TotalCents int
	// Existing is the status of an order already made with this idempotency
	// key ("paid", "pending", ...), or "" when this request created the order.
	Existing string
}

// checkoutLine is one cart line as checkout needs it.
type checkoutLine struct {
	OfferID     int64  `db:"offer_id"`
	Quantity    int    `db:"quantity"`
	PriceCents  int    `db:"price_cents"`
	ProductName string `db:"product_name"`
}

// checkout buys everything in the user's cart and returns the order id.
// idempotencyKey identifies this payment attempt (see orders.idempotency_key).
func checkout(ctx context.Context, pool *pgxpool.Pool, payments paymentProvider, userID int64, idempotencyKey, method string) (int64, error) {
	if err := releaseStaleReservations(ctx, pool); err != nil {
		return 0, err
	}

	res, err := reserveOrder(ctx, pool, userID, idempotencyKey)
	if err != nil {
		return 0, err
	}
	// A repeated request: answer as the first one was answered, never charge again.
	switch res.Existing {
	case "paid":
		return res.OrderID, nil
	case "pending":
		return res.OrderID, errOrderInProgress
	case "failed":
		return res.OrderID, errPaymentDeclined
	case "expired":
		return res.OrderID, errCheckoutExpired
	}

	chargeErr := payments.Charge(ctx, payment{OrderID: res.OrderID, AmountCents: res.TotalCents, Method: method})

	// From here the outcome must be recorded even if the buyer closes the tab:
	// that cancels the request's context, and every query using it would fail,
	// leaving the order pending until it expires. WithoutCancel keeps the
	// context's values but drops the cancellation.
	finishCtx := context.WithoutCancel(ctx)
	if chargeErr != nil {
		if err := releaseOrder(finishCtx, pool, res.OrderID, "failed"); err != nil {
			return res.OrderID, err
		}
		return res.OrderID, chargeErr
	}
	return res.OrderID, completeOrder(finishCtx, pool, res.OrderID, userID)
}

// reserveKeysSQL marks up to $2 available keys of offer $1 as reserved and
// returns their ids.
//
// FOR UPDATE locks the chosen rows until the transaction ends, so no other
// checkout can take the same keys. SKIP LOCKED makes a second buyer skip keys
// that a first buyer has locked and take the next free ones, instead of
// waiting. If fewer than $2 come back, there are not enough keys left.
// (order_items.key_id being UNIQUE is a second, independent guarantee.)
const reserveKeysSQL = `
UPDATE keys SET status = 'reserved'
WHERE id IN (
    SELECT id FROM keys
    WHERE offer_id = $1 AND status = 'available'
    ORDER BY id
    LIMIT $2
    FOR UPDATE SKIP LOCKED)
RETURNING id`

// reserveOrder is stage 1, in one transaction: if anything fails (one game has
// too few keys, say), nothing is reserved and no order exists.
func reserveOrder(ctx context.Context, pool *pgxpool.Pool, userID int64, idempotencyKey string) (reservation, error) {
	var res reservation
	err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		// Lock the user's cart row. A second checkout of the same cart (a double
		// click) waits here until the first one's transaction ends, and then
		// finds its order in the next query.
		var cartID int64
		err := tx.QueryRow(ctx, `SELECT id FROM carts WHERE user_id = $1 FOR UPDATE`, userID).Scan(&cartID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errCartEmpty
		}
		if err != nil {
			return err
		}

		err = tx.QueryRow(ctx,
			`SELECT id, status, total_cents FROM orders WHERE user_id = $1 AND idempotency_key = $2`,
			userID, idempotencyKey,
		).Scan(&res.OrderID, &res.Existing, &res.TotalCents)
		if err == nil {
			return nil // seen this request before; checkout decides what to answer
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// Prices are read here, from the offers, never sent by the browser:
		// the buyer cannot choose what they pay.
		rows, err := tx.Query(ctx, `
			SELECT ci.offer_id, ci.quantity, o.price_cents, p.name AS product_name
			FROM cart_items ci
			JOIN offers o   ON o.id = ci.offer_id
			JOIN products p ON p.id = o.product_id
			WHERE ci.cart_id = $1
			ORDER BY ci.offer_id`, cartID)
		if err != nil {
			return err
		}
		lines, err := pgx.CollectRows(rows, pgx.RowToStructByName[checkoutLine])
		if err != nil {
			return err
		}
		if len(lines) == 0 {
			return errCartEmpty
		}
		for _, l := range lines {
			res.TotalCents += l.PriceCents * l.Quantity
		}

		err = tx.QueryRow(ctx,
			`INSERT INTO orders (user_id, idempotency_key, total_cents) VALUES ($1, $2, $3) RETURNING id`,
			userID, idempotencyKey, res.TotalCents,
		).Scan(&res.OrderID)
		if err != nil {
			return err
		}

		for _, l := range lines {
			rows, err := tx.Query(ctx, reserveKeysSQL, l.OfferID, l.Quantity)
			if err != nil {
				return err
			}
			// RowTo[int64] reads a single-column row into an int64.
			keyIDs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
			if err != nil {
				return err
			}
			if len(keyIDs) < l.Quantity {
				// Returning an error rolls back the whole transaction, including
				// keys already reserved for earlier lines and the order itself.
				return outOfStockError{Name: l.ProductName, Available: len(keyIDs)}
			}
			// unnest turns the array of key ids into one row per key, so one
			// statement writes all of this line's order items.
			_, err = tx.Exec(ctx, `
				INSERT INTO order_items (order_id, offer_id, key_id, price_cents)
				SELECT $1, $2, unnest($3::bigint[]), $4`,
				res.OrderID, l.OfferID, keyIDs, l.PriceCents)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return res, err
}

// completeOrder is stage 3 after a successful charge: keys sold, order paid,
// and the bought offers removed from the cart (anything added meanwhile stays).
func completeOrder(ctx context.Context, pool *pgxpool.Pool, orderID, userID int64) error {
	return database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		// The status check makes this a no-op if the order is no longer pending
		// (expired meanwhile); RowsAffected tells us whether it matched.
		tag, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'paid', paid_at = now() WHERE id = $1 AND status = 'pending'`, orderID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			log.Printf("ORDER %d WAS PAID BUT ITS RESERVATION HAD EXPIRED: needs a refund", orderID)
			return errReservationLost
		}
		_, err = tx.Exec(ctx,
			`UPDATE keys SET status = 'sold' WHERE id IN (SELECT key_id FROM order_items WHERE order_id = $1)`, orderID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			DELETE FROM cart_items
			WHERE cart_id = (SELECT id FROM carts WHERE user_id = $2)
			  AND offer_id IN (SELECT offer_id FROM order_items WHERE order_id = $1)`, orderID, userID)
		return err
	})
}

// Releasing an order's keys takes three changes, written as one statement so
// they happen together. Each part of a WITH statement sees the database as it
// was when the statement began, so the keys update still sees the key ids
// that the last part sets to NULL.
const releaseOrderSQL = `
WITH released AS (
    UPDATE orders SET status = $2 WHERE id = $1 AND status = 'pending' RETURNING id
), freed_keys AS (
    UPDATE keys SET status = 'available'
    WHERE id IN (SELECT key_id FROM order_items WHERE order_id IN (SELECT id FROM released))
)
UPDATE order_items SET key_id = NULL WHERE order_id IN (SELECT id FROM released)`

// releaseOrder is stage 3 after a declined charge: the keys go back on sale and
// the order is marked with status (failed).
func releaseOrder(ctx context.Context, pool *pgxpool.Pool, orderID int64, status string) error {
	_, err := pool.Exec(ctx, releaseOrderSQL, orderID, status)
	return err
}

// releaseStaleSQL is releaseOrderSQL for every pending order older than $1.
const releaseStaleSQL = `
WITH released AS (
    UPDATE orders SET status = 'expired'
    WHERE status = 'pending' AND created_at < now() - $1::interval
    RETURNING id
), freed_keys AS (
    UPDATE keys SET status = 'available'
    WHERE id IN (SELECT key_id FROM order_items WHERE order_id IN (SELECT id FROM released))
)
UPDATE order_items SET key_id = NULL WHERE order_id IN (SELECT id FROM released)`

// releaseStaleReservations puts the keys of abandoned checkouts back on sale.
// It runs at the start of every checkout, which is the only moment reserved
// keys matter, so no background job is needed.
func releaseStaleReservations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, releaseStaleSQL, reservationTimeout)
	return err
}

// checkoutHandler is POST /api/checkout with {"payment_method": "test_card"}
// and an Idempotency-Key header. The browser makes one key per payment attempt
// and sends it again on a retry of that attempt.
func checkoutHandler(pool *pgxpool.Pool, payments paymentProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := requireUser(w, r, pool)
		if !ok {
			return
		}
		key := r.Header.Get("Idempotency-Key")
		if key == "" || len(key) > 100 {
			writeError(w, http.StatusBadRequest, "send an Idempotency-Key header (1 to 100 characters)")
			return
		}
		var in struct {
			PaymentMethod string `json:"payment_method"`
		}
		if err := readJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if !paymentMethods[in.PaymentMethod] { // a missing map key gives false
			writeError(w, http.StatusBadRequest, "unknown payment method")
			return
		}

		orderID, err := checkout(r.Context(), pool, payments, u.ID, key, in.PaymentMethod)
		var stockErr outOfStockError
		switch {
		case err == nil:
			order, err := getOrder(r.Context(), pool, u.ID, orderID)
			if err != nil {
				log.Printf("checkout: load order %d: %v", orderID, err)
				writeError(w, http.StatusInternalServerError, "your order is paid, but could not be shown; see your account")
				return
			}
			writeJSON(w, http.StatusOK, order)
		case errors.Is(err, errCartEmpty):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.As(err, &stockErr):
			writeError(w, http.StatusConflict, stockErr.Error()+"; update your cart and try again")
		case errors.Is(err, errOrderInProgress):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, errCheckoutExpired):
			// 410 Gone, not 409: the browser must start a new attempt (a new
			// idempotency key), whereas after "in progress" it should keep its key.
			writeError(w, http.StatusGone, err.Error())
		case errors.Is(err, errPaymentDeclined):
			// 402 Payment Required: the standard status for a refused payment.
			writeError(w, http.StatusPaymentRequired, "your payment was declined; nothing was charged and the keys were released")
		default:
			// Not "nothing was charged": this also covers a failure to record a
			// payment that went through.
			log.Printf("checkout for user %d: %v", u.ID, err)
			writeError(w, http.StatusInternalServerError, "checkout failed; check your orders before trying again")
		}
	}
}

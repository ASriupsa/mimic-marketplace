-- Carts and orders (step 9).

-- A cart belongs to a signed-in user, or to an anonymous browser that holds a
-- random token in its "cart" cookie (only the token's hash is stored, as for
-- sessions). On sign-in the anonymous cart is merged into the user's.
CREATE TABLE carts (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint UNIQUE REFERENCES users (id) ON DELETE CASCADE, -- one cart per user
    token_hash bytea UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- Exactly one owner: a user or a browser, never both or neither.
    CHECK ((user_id IS NULL) <> (token_hash IS NULL))
);

CREATE TABLE cart_items (
    cart_id  bigint NOT NULL REFERENCES carts (id) ON DELETE CASCADE,
    offer_id bigint NOT NULL REFERENCES offers (id),
    quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),
    PRIMARY KEY (cart_id, offer_id) -- an offer appears once; more of it raises quantity
);

CREATE TABLE orders (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         bigint NOT NULL REFERENCES users (id),
    -- pending: keys reserved, payment running. paid: keys sold and shown.
    -- failed: payment declined, keys released. expired: abandoned while
    -- pending (see releaseStaleReservations), keys released.
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'paid', 'failed', 'expired')),
    total_cents     integer NOT NULL CHECK (total_cents > 0),
    -- Sent by the browser with each payment attempt. Repeating a request with
    -- the same key (a double click, a retry after a timeout) finds this order
    -- instead of creating and charging a second one.
    idempotency_key text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    paid_at         timestamptz,
    UNIQUE (user_id, idempotency_key)
);

-- One row per delivered key: buying 2 of an offer gives two rows.
CREATE TABLE order_items (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id    bigint NOT NULL REFERENCES orders (id),
    offer_id    bigint NOT NULL REFERENCES offers (id),
    -- UNIQUE: a key can be in at most one order line, so the database itself
    -- refuses to hand one key to two buyers. When a failed or expired order
    -- releases its keys, key_id is set to NULL (UNIQUE ignores NULLs), and the
    -- line stays as a record of what was attempted.
    key_id      bigint UNIQUE REFERENCES keys (id),
    -- The price paid, copied from the offer: later price changes must not
    -- change past orders.
    price_cents integer NOT NULL CHECK (price_cents > 0)
);

-- Order history lists a user's orders, newest first.
CREATE INDEX orders_by_user ON orders (user_id, created_at DESC);
CREATE INDEX order_items_by_order ON order_items (order_id);

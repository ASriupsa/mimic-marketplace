-- Catalog: what is for sale, who sells it, and the keys themselves.
-- Users, carts, orders and homepage blocks get their own migrations in the
-- steps that build them, so each table is designed alongside the code that uses it.

-- Every table uses the same kind of id: a 64-bit integer that Postgres assigns.
-- GENERATED ALWAYS means the application can never pick an id itself.

-- Store front, e.g. Steam or PlayStation. A key only works on its platform.
CREATE TABLE platforms (
    id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug text NOT NULL UNIQUE, -- stable name for URLs and filters: ?platform=steam
    name text NOT NULL         -- display name, free to change
);

-- Where a key can be activated, e.g. Global or Europe.
CREATE TABLE regions (
    id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug text NOT NULL UNIQUE,
    name text NOT NULL
);

-- A game. Platform, region and price are not here: they belong to each seller's
-- offer, because the same game is sold on several platforms at different prices.
CREATE TABLE products (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug         text NOT NULL UNIQUE,
    name         text NOT NULL,
    description  text NOT NULL,
    developer    text NOT NULL,
    publisher    text NOT NULL,
    release_date date NOT NULL,
    cover_url    text, -- NULL until cover images are chosen in step 5
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sellers (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug   text NOT NULL UNIQUE,
    name   text NOT NULL,
    rating numeric(2, 1) NOT NULL CHECK (rating BETWEEN 0 AND 5) -- e.g. 4.8
);

-- One seller's listing of one game, for one platform and region, at one price.
-- REFERENCES (a foreign key) makes Postgres reject an offer that points at a
-- missing product, and refuse to delete a product that still has offers.
CREATE TABLE offers (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id  bigint NOT NULL REFERENCES products (id),
    seller_id   bigint NOT NULL REFERENCES sellers (id),
    platform_id bigint NOT NULL REFERENCES platforms (id),
    region_id   bigint NOT NULL REFERENCES regions (id),
    -- Money is whole euro cents in an integer. Floating-point numbers cannot
    -- hold values like 0.10 exactly, and prices must never drift by rounding.
    price_cents integer NOT NULL CHECK (price_cents > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    -- A seller lists a given game/platform/region once; changing the price
    -- updates that row instead of adding a second one.
    UNIQUE (product_id, seller_id, platform_id, region_id)
);

-- A single activation code. Stock for an offer is its number of available keys.
CREATE TABLE keys (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    offer_id   bigint NOT NULL REFERENCES offers (id),
    -- Plain text keeps the demo simple; a real shop would encrypt codes at rest.
    code       text NOT NULL UNIQUE,
    -- text with a CHECK instead of a Postgres ENUM type: allowing a new status
    -- later means replacing one constraint, which is simpler than ALTER TYPE.
    status     text NOT NULL DEFAULT 'available'
               CHECK (status IN ('available', 'reserved', 'sold')),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Counting stock and picking a key at checkout both ask for "available keys of
-- offer X". A partial index stores only the available rows, so it stays small
-- as keys are sold, and answers that question without scanning the table.
CREATE INDEX keys_available_by_offer ON keys (offer_id) WHERE status = 'available';

-- No other indexes yet. UNIQUE already creates one (offers' unique index also
-- serves "all offers for product X", since product_id is its first column), and
-- at a few hundred offers a full table read is as fast as an index. Search
-- indexes arrive with search in step 6.

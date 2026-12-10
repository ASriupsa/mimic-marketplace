package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- GET /api/filters ----

// filterOption is one choice in a filter list. The `db` tags name the SQL
// columns each field is read from; the `json` tags name the fields sent out.
type filterOption struct {
	Slug string `db:"slug" json:"slug"`
	Name string `db:"name" json:"name"`
}

type filtersResponse struct {
	Platforms []filterOption `json:"platforms"`
	Regions   []filterOption `json:"regions"`
}

// filtersHandler lists the platforms and regions the store can be filtered by.
// They come from the database so that adding a platform needs no frontend change.
func filtersHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		platforms, err := listOptions(r.Context(), pool, `SELECT slug, name FROM platforms ORDER BY name`)
		if err != nil {
			log.Printf("filters: platforms: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load filters")
			return
		}
		regions, err := listOptions(r.Context(), pool, `SELECT slug, name FROM regions ORDER BY id`)
		if err != nil {
			log.Printf("filters: regions: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load filters")
			return
		}
		writeJSON(w, http.StatusOK, filtersResponse{Platforms: platforms, Regions: regions})
	}
}

// listOptions runs a query returning slug and name columns.
func listOptions(ctx context.Context, pool *pgxpool.Pool, sql string) ([]filterOption, error) {
	rows, err := pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	// CollectRows reads every row, closes the result and reports any error
	// that happened while reading, which a hand-written loop can easily forget.
	return pgx.CollectRows(rows, pgx.RowToStructByName[filterOption])
}

// ---- GET /api/products: reading the query string ----

const pageSize = 24

// Upper bound for price filters: 100,000 euros. It keeps the number inside the
// database's integer range, so absurd input gets a 400 instead of a 500.
const maxPriceCents = 10_000_000

// sortOrders maps each allowed ?sort= value to a fixed ORDER BY clause.
// SQL placeholders ($1) can carry values but not column names or ASC/DESC, so
// the client only picks a key and the SQL text comes from this map: user input
// never becomes part of the SQL. id is the tie-breaker, so products with
// equal prices keep a stable order and never jump between pages.
// The column names are those of the "relevant" step in productsSQL.
var sortOrders = map[string]string{
	"relevance":  "score DESC, starts_word DESC, name ASC, id",
	"newest":     "release_date DESC, id",
	"price_asc":  "from_price_cents ASC, id",
	"price_desc": "from_price_cents DESC, id",
	"name":       "name ASC, id",
}

// maxSearchLength caps ?q=. No game name comes close, and it bounds the work
// one request can cause.
const maxSearchLength = 100

// Search tuning, chosen by trying typical typos and partial names against the
// seed data (see 0002_search.sql). A product matches a search when its name
// contains the search text, or when its pg_trgm word_similarity score (0 to 1)
// is at least searchMinScore AND within searchMaxGap of the best score for that
// search. The gap rule is what keeps "elden" from also returning "Elder
// Scrolls" (0.67 against Elden Ring's 1.0), while "eldn rign" still finds
// Elden Ring (0.38, the best score for that search). A single fixed threshold
// cannot do both.
const (
	searchMinScore = 0.35
	searchMaxGap   = 0.25
)

// storeQuery holds the store filters after validation.
type storeQuery struct {
	Platforms []string // platform slugs; empty means "any platform"
	Regions   []string // region slugs; empty means "any region"
	MinPrice  *int     // cents; nil means "no lower limit"
	MaxPrice  *int     // cents; nil means "no upper limit"
	Search    string
	Sort      string
	Page      int
}

// parseStoreQuery validates the query string. It is a plain function of its
// input, with no database or HTTP involved, so it can be unit-tested directly.
func parseStoreQuery(q url.Values) (storeQuery, error) {
	sq := storeQuery{
		Platforms: nonEmpty(q["platform"]),
		Regions:   nonEmpty(q["region"]),
		Search:    strings.TrimSpace(q.Get("q")),
		Sort:      q.Get("sort"),
		Page:      1,
	}

	// len counts bytes, not letters; for a sanity limit on input that is fine.
	if len(sq.Search) > maxSearchLength {
		return storeQuery{}, fmt.Errorf("q must be at most %d characters", maxSearchLength)
	}

	// A search lists the best matches first unless another order is asked for.
	if sq.Sort == "" {
		if sq.Search != "" {
			sq.Sort = "relevance"
		} else {
			sq.Sort = "newest"
		}
	}
	if _, ok := sortOrders[sq.Sort]; !ok {
		return storeQuery{}, fmt.Errorf("unknown sort %q", sq.Sort)
	}
	if sq.Sort == "relevance" && sq.Search == "" {
		return storeQuery{}, fmt.Errorf("sort=relevance needs a search (q)")
	}

	var err error
	if sq.MinPrice, err = optionalPrice(q, "min_price"); err != nil {
		return storeQuery{}, err
	}
	if sq.MaxPrice, err = optionalPrice(q, "max_price"); err != nil {
		return storeQuery{}, err
	}
	if sq.MinPrice != nil && sq.MaxPrice != nil && *sq.MinPrice > *sq.MaxPrice {
		return storeQuery{}, fmt.Errorf("min_price is greater than max_price")
	}

	if v := q.Get("page"); v != "" {
		page, err := strconv.Atoi(v)
		if err != nil || page < 1 {
			return storeQuery{}, fmt.Errorf("page must be a whole number, 1 or more")
		}
		sq.Page = page
	}
	return sq, nil
}

// optionalPrice reads a price in cents. A missing parameter is not an error:
// it returns nil, meaning "no limit".
func optionalPrice(q url.Values, key string) (*int, error) {
	v := q.Get(key)
	if v == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > maxPriceCents {
		return nil, fmt.Errorf("%s must be a whole number of cents between 0 and %d", key, maxPriceCents)
	}
	return &n, nil
}

// nonEmpty drops blank values, so ?platform= (nothing selected) means "any".
func nonEmpty(values []string) []string {
	var out []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// ---- GET /api/products: querying ----

// productCard is one game in the store grid.
type productCard struct {
	Slug           string   `db:"slug" json:"slug"`
	Name           string   `db:"name" json:"name"`
	CoverURL       *string  `db:"cover_url" json:"cover_url"` // nil (JSON null) until covers are added
	FromPriceCents int      `db:"from_price_cents" json:"from_price_cents"`
	OfferCount     int      `db:"offer_count" json:"offer_count"`
	Platforms      []string `db:"platforms" json:"platforms"`
	// The same total is on every row (see the query); json:"-" leaves it out of
	// each card, and the handler sends it once at the top level instead.
	Total int `db:"total" json:"-"`
}

type productsResponse struct {
	Items    []productCard `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// productsSQL is completed by listProducts with an ORDER BY from sortOrders.
//
// Filters with no value are switched off rather than left out of the SQL: an
// empty list or a NULL price makes its condition true for every row. That keeps
// one fixed query text instead of SQL assembled from pieces.
const productsSQL = `
WITH matching_offers AS (
    -- Offers that pass every filter at once and still have a key to sell.
    SELECT o.product_id, o.price_cents, pl.slug AS platform
    FROM offers o
    JOIN platforms pl ON pl.id = o.platform_id
    JOIN regions r    ON r.id = o.region_id
    WHERE (coalesce(cardinality($1::text[]), 0) = 0 OR pl.slug = ANY ($1))
      AND (coalesce(cardinality($2::text[]), 0) = 0 OR r.slug = ANY ($2))
      AND ($3::integer IS NULL OR o.price_cents >= $3)
      AND ($4::integer IS NULL OR o.price_cents <= $4)
      AND EXISTS (SELECT 1 FROM keys k WHERE k.offer_id = o.id AND k.status = 'available')
),
scored AS (
    -- One row per product, with its search score from 0 to 1. Without a
    -- search every product scores 1. A name that contains the search text also
    -- scores 1; strpos is a plain substring test, so characters such as % or _
    -- in the search are just characters (ILIKE would treat them as wildcards).
    -- Otherwise word_similarity measures how well the search matches the
    -- best-matching part of the name, which is what tolerates typos.
    SELECT p.id, p.slug, p.name, p.cover_url, p.release_date,
           min(m.price_cents)                                 AS from_price_cents,
           count(*)                                           AS offer_count,
           array_agg(DISTINCT m.platform ORDER BY m.platform) AS platforms,
           CASE WHEN $5::text = '' OR strpos(lower(p.name), lower($5)) > 0 THEN 1
                ELSE word_similarity($5, p.name)
           END                                                AS score,
           -- Tie-breaker for equal scores: a word of the name starts with the
           -- search ("re" -> Red Dead before Assassin's Creed).
           strpos(' ' || lower(p.name), ' ' || lower($5)) > 0 AS starts_word
    FROM products p
    JOIN matching_offers m ON m.product_id = p.id
    GROUP BY p.id
),
relevant AS (
    -- best is the highest score among the filtered products; the WHERE below
    -- keeps only scores close to it (searchMinScore and searchMaxGap in Go).
    SELECT *, max(score) OVER () AS best
    FROM scored
)
SELECT slug, name, cover_url, from_price_cents, offer_count, platforms,
       -- A window function runs after WHERE, so this counts the matching
       -- products before LIMIT keeps one page: the total for the pager.
       count(*) OVER () AS total
FROM relevant
WHERE score >= greatest($8::real, best - $9::real)`

// listProducts returns one page of products and the total number that match.
func listProducts(ctx context.Context, pool *pgxpool.Pool, sq storeQuery) ([]productCard, int, error) {
	// Safe to concatenate: the ORDER BY text comes from our own map, never from the request.
	query := productsSQL + "\nORDER BY " + sortOrders[sq.Sort] + "\nLIMIT $6 OFFSET $7"
	offset := (sq.Page - 1) * pageSize

	rows, err := pool.Query(ctx, query,
		sq.Platforms, sq.Regions, sq.MinPrice, sq.MaxPrice, sq.Search, pageSize, offset,
		searchMinScore, searchMaxGap)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[productCard])
	if err != nil {
		return nil, 0, err
	}

	// A page past the end has no rows to carry the total. Reporting 0 then is
	// acceptable: the frontend only offers pages that exist.
	total := 0
	if len(items) > 0 {
		total = items[0].Total
	}
	return items, total, nil
}

// productsHandler serves GET /api/products.
func productsHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sq, err := parseStoreQuery(r.URL.Query())
		if err != nil {
			// The client's mistake: say exactly what was wrong.
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		items, total, err := listProducts(r.Context(), pool, sq)
		if err != nil {
			log.Printf("products: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load products")
			return
		}

		writeJSON(w, http.StatusOK, productsResponse{
			Items:    items,
			Total:    total,
			Page:     sq.Page,
			PageSize: pageSize,
		})
	}
}

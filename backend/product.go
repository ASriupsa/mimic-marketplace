package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- GET /api/products/{slug}: one game and the offers to compare ----

// productDetail is everything the product page shows.
type productDetail struct {
	Slug        string  `db:"slug" json:"slug"`
	Name        string  `db:"name" json:"name"`
	Description string  `db:"description" json:"description"`
	Developer   string  `db:"developer" json:"developer"`
	Publisher   string  `db:"publisher" json:"publisher"`
	ReleaseDate string  `db:"release_date" json:"release_date"` // "2022-02-25", formatted by the SQL
	CoverURL    *string `db:"cover_url" json:"cover_url"`
	// Filled by a second query; db:"-" tells pgx this field is not a column.
	Offers []productOffer `db:"-" json:"offers"`
}

// productOffer is one seller's listing: what the buyer compares.
// The fields are flat (seller_name, not seller.name) because each one is a
// column of the query and pgx maps columns to fields by name.
type productOffer struct {
	ID           int64   `db:"id" json:"id"` // the cart (step 9) adds offers by id
	PriceCents   int     `db:"price_cents" json:"price_cents"`
	Stock        int     `db:"stock" json:"stock"` // available keys
	SellerSlug   string  `db:"seller_slug" json:"seller_slug"`
	SellerName   string  `db:"seller_name" json:"seller_name"`
	SellerRating float64 `db:"seller_rating" json:"seller_rating"`
	PlatformSlug string  `db:"platform_slug" json:"platform_slug"`
	PlatformName string  `db:"platform_name" json:"platform_name"`
	RegionSlug   string  `db:"region_slug" json:"region_slug"`
	RegionName   string  `db:"region_name" json:"region_name"`
}

const productSQL = `
SELECT slug, name, description, developer, publisher,
       to_char(release_date, 'YYYY-MM-DD') AS release_date, cover_url
FROM products
WHERE slug = $1`

// offersSQL lists the offers that can be bought now. The plain JOIN on keys
// drops offers with no available key, the same rule the store listing uses, so
// the page never shows a price the store did not count. Cheapest first; for
// equal prices the better-rated seller first; id keeps the order stable.
const offersSQL = `
SELECT o.id, o.price_cents, count(k.id) AS stock,
       s.slug AS seller_slug, s.name AS seller_name, s.rating AS seller_rating,
       pl.slug AS platform_slug, pl.name AS platform_name,
       r.slug AS region_slug, r.name AS region_name
FROM offers o
JOIN products p   ON p.id = o.product_id
JOIN sellers s    ON s.id = o.seller_id
JOIN platforms pl ON pl.id = o.platform_id
JOIN regions r    ON r.id = o.region_id
JOIN keys k       ON k.offer_id = o.id AND k.status = 'available'
WHERE p.slug = $1
GROUP BY o.id, s.id, pl.id, r.id
ORDER BY o.price_cents, s.rating DESC, o.id`

// errProductNotFound lets the handler tell "no such game" (404) from a
// database failure (500).
var errProductNotFound = errors.New("product not found")

func productHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// {slug} in the route pattern; for /api/products/hades this is "hades".
		slug := r.PathValue("slug")

		product, err := getProduct(r.Context(), pool, slug)
		if errors.Is(err, errProductNotFound) {
			writeError(w, http.StatusNotFound, "no product with that slug")
			return
		}
		if err != nil {
			log.Printf("product %q: %v", slug, err)
			writeError(w, http.StatusInternalServerError, "could not load the product")
			return
		}
		writeJSON(w, http.StatusOK, product)
	}
}

// getProduct loads one product and its buyable offers. Two simple queries are
// easier to read and debug than one query that nests the offers inside the
// product row.
func getProduct(ctx context.Context, pool *pgxpool.Pool, slug string) (productDetail, error) {
	rows, err := pool.Query(ctx, productSQL, slug)
	if err != nil {
		return productDetail{}, err
	}
	// CollectExactlyOneRow returns pgx.ErrNoRows when the slug matches nothing.
	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[productDetail])
	if errors.Is(err, pgx.ErrNoRows) {
		return productDetail{}, errProductNotFound
	}
	if err != nil {
		return productDetail{}, err
	}

	rows, err = pool.Query(ctx, offersSQL, slug)
	if err != nil {
		return productDetail{}, err
	}
	// For a sold-out game this is an empty list, sent as [] (CollectRows starts
	// from an empty slice, never nil, so the JSON is never null).
	product.Offers, err = pgx.CollectRows(rows, pgx.RowToStructByName[productOffer])
	if err != nil {
		return productDetail{}, err
	}
	return product, nil
}

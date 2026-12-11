package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The homepage is server-driven: home_blocks (migration 0005) lists the blocks
// in order, and each block's source below fills it from the catalog. The
// frontend knows only the two block types (banner and products) and draws
// whatever arrives, so the homepage changes without a frontend release.

// ---- What GET /api/home returns ----

// homeProduct is a game in a homepage block. Its JSON matches the store's
// productCard, so the frontend can draw it with the same tile, plus a discount
// for deals.
type homeProduct struct {
	Slug           string   `db:"slug" json:"slug"`
	Name           string   `db:"name" json:"name"`
	CoverURL       *string  `db:"cover_url" json:"cover_url"`
	FromPriceCents int      `db:"from_price_cents" json:"from_price_cents"`
	OfferCount     int      `db:"offer_count" json:"offer_count"`
	Platforms      []string `db:"platforms" json:"platforms"`
	// How far the cheapest offer is below the game's usual price, in percent;
	// nil (JSON null) outside the deals block.
	DiscountPercent *int `db:"discount_percent" json:"discount_percent"`
}

// bannerBlock is a large feature of one game. Type is always "banner"; the
// frontend reads it to choose how to draw the block.
type bannerBlock struct {
	Type    string      `json:"type"`
	ID      int64       `json:"id"`
	Title   string      `json:"title"`
	Text    string      `json:"text"`
	Product homeProduct `json:"product"`
}

// productsBlock is a titled row of games. Type is always "products".
type productsBlock struct {
	Type  string `json:"type"`
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// Where "See all" goes; omitempty leaves the field out when it is "", and
	// the frontend then shows no link.
	Link  string        `json:"link,omitempty"`
	Items []homeProduct `json:"items"`
}

type homeResponse struct {
	// []any: the list holds both block types. encoding/json writes each
	// element using its real type, so every block keeps its own fields.
	Blocks []any `json:"blocks"`
}

// ---- The queries behind the blocks ----

// listedSQL starts every block query: the games that have at least one offer
// with a key for sale, with the same price and platform summary as the store.
// It looks at the whole catalog each time, which is fine at a few dozen games;
// a large catalog would keep these numbers in a table updated on each sale.
//
// median_price_cents is the middle price of the game's offers: the usual price
// a deal is measured against. The catalog has no publisher list price, and an
// average would be pulled down by the very offer that is the deal.
const listedSQL = `
WITH listed AS (
    SELECT p.id, p.slug, p.name, p.cover_url, p.release_date,
           min(o.price_cents)                                  AS from_price_cents,
           percentile_cont(0.5) WITHIN GROUP (ORDER BY o.price_cents) AS median_price_cents,
           count(*)                                            AS offer_count,
           array_agg(DISTINCT pl.slug ORDER BY pl.slug)        AS platforms
    FROM products p
    JOIN offers o     ON o.product_id = p.id
    JOIN platforms pl ON pl.id = o.platform_id
    WHERE EXISTS (SELECT 1 FROM keys k WHERE k.offer_id = o.id AND k.status = 'available')
    GROUP BY p.id
)
`

// Each block query adds its own SELECT to listedSQL. The + joins string
// constants when the program is compiled, so this costs nothing at run time.
// $1 is always the number of games to return.

// Best sellers: the most keys sold in the last 30 days. Until there are
// enough sales (a new shop, or the demo), games sold equally often are ranked
// by how many offers they have, since sellers list what buyers ask for.
const bestSellersSQL = listedSQL + `
SELECT l.slug, l.name, l.cover_url, l.from_price_cents, l.offer_count, l.platforms,
       NULL::integer AS discount_percent
FROM listed l
LEFT JOIN (
    SELECT o.product_id, count(*) AS sold
    FROM order_items oi
    JOIN orders ord ON ord.id = oi.order_id
    JOIN offers o   ON o.id = oi.offer_id
    WHERE ord.status = 'paid' AND ord.paid_at > now() - interval '30 days'
    GROUP BY o.product_id
) s ON s.product_id = l.id
ORDER BY coalesce(s.sold, 0) DESC, l.offer_count DESC, l.name
LIMIT $1`

// minDealPercent: a game is a deal when its cheapest offer is at least this
// much below its median price. Smaller gaps are ordinary price differences
// between sellers: in the demo data almost every game has one of 10%.
const minDealPercent = 20

// Deals: the largest discounts first. $2 is minDealPercent.
const dealsSQL = listedSQL + `
SELECT slug, name, cover_url, from_price_cents, offer_count, platforms, discount_percent
FROM (
    SELECT *, round(100 * (1 - from_price_cents / median_price_cents))::integer AS discount_percent
    FROM listed
) d
WHERE discount_percent >= $2
ORDER BY discount_percent DESC, name
LIMIT $1`

// New releases: the most recent release dates first.
const newReleasesSQL = listedSQL + `
SELECT slug, name, cover_url, from_price_cents, offer_count, platforms,
       NULL::integer AS discount_percent
FROM listed
ORDER BY release_date DESC, name
LIMIT $1`

// The banner's game, by slug ($1). No row means it has nothing for sale.
const bannerProductSQL = listedSQL + `
SELECT slug, name, cover_url, from_price_cents, offer_count, platforms,
       NULL::integer AS discount_percent
FROM listed
WHERE slug = $1`

// ---- Block sources ----

// homeBlockRow is one row of home_blocks.
type homeBlockRow struct {
	ID     int64  `db:"id"`
	Source string `db:"source"`
	Title  string `db:"title"`
	// The jsonb column arrives as its JSON text; each source decodes the
	// settings it needs into a struct of its own.
	Settings []byte `db:"settings"`
}

// blockSource fills one block. It returns the block to send, or nil when the
// block has nothing to show (no deals today, the banner's game sold out).
type blockSource func(ctx context.Context, pool *pgxpool.Pool, row homeBlockRow) (any, error)

// blockSources maps home_blocks.source to the code that fills that block.
// Adding a homepage row of a new kind means one function and one entry here;
// the frontend needs no change as long as it returns a known block type.
var blockSources = map[string]blockSource{
	"banner":       loadBanner,
	"best_sellers": productRow(bestSellersSQL),
	"deals":        productRow(dealsSQL, minDealPercent),
	"new_releases": productRow(newReleasesSQL),
}

// Bounds for a row's "limit" setting. The upper one keeps a mistyped setting
// from turning the homepage into the whole catalog.
const (
	defaultRowLimit = 8
	maxRowLimit     = 24
)

// productRow makes the source for a row of games. query is one of the block
// queries above; extraArgs follow the limit as $2, $3...
// (The ... makes the function accept any number of trailing arguments, which
// arrive as a slice.)
func productRow(query string, extraArgs ...any) blockSource {
	return func(ctx context.Context, pool *pgxpool.Pool, row homeBlockRow) (any, error) {
		var settings struct {
			Limit int    `json:"limit"`
			Link  string `json:"link"`
		}
		if err := json.Unmarshal(row.Settings, &settings); err != nil {
			return nil, fmt.Errorf("settings: %w", err)
		}
		if settings.Limit <= 0 || settings.Limit > maxRowLimit {
			settings.Limit = defaultRowLimit
		}

		args := append([]any{settings.Limit}, extraArgs...)
		rows, err := pool.Query(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		items, err := pgx.CollectRows(rows, pgx.RowToStructByName[homeProduct])
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return nil, nil // an empty row is not worth a heading
		}
		return productsBlock{Type: "products", ID: row.ID, Title: row.Title, Link: settings.Link, Items: items}, nil
	}
}

// loadBanner features the game named in the settings.
func loadBanner(ctx context.Context, pool *pgxpool.Pool, row homeBlockRow) (any, error) {
	var settings struct {
		Product string `json:"product"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal(row.Settings, &settings); err != nil {
		return nil, fmt.Errorf("settings: %w", err)
	}

	rows, err := pool.Query(ctx, bannerProductSQL, settings.Product)
	if err != nil {
		return nil, err
	}
	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[homeProduct])
	if errors.Is(err, pgx.ErrNoRows) {
		// Not an error worth a 500: the game sold out or the slug is wrong.
		// The log says which, for whoever edits the layout.
		log.Printf("home: banner %d: %q has nothing for sale; block hidden", row.ID, settings.Product)
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return bannerBlock{Type: "banner", ID: row.ID, Title: row.Title, Text: settings.Text, Product: product}, nil
}

// ---- GET /api/home ----

// homeHandler returns the enabled blocks in position order. Each block is
// loaded on its own, at the same time as the others, and a block that fails
// is left out (and logged) rather than failing the whole page: a broken
// "Deals" query should cost one row of the homepage, not all of it.
func homeHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		rows, err := pool.Query(ctx,
			`SELECT id, source, title, settings FROM home_blocks WHERE enabled ORDER BY position`)
		if err != nil {
			log.Printf("home: layout: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load the homepage")
			return
		}
		layout, err := pgx.CollectRows(rows, pgx.RowToStructByName[homeBlockRow])
		if err != nil {
			log.Printf("home: layout: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load the homepage")
			return
		}

		// results[i] is filled by the goroutine for layout[i], so the blocks
		// keep their order however the queries finish. Goroutines writing to
		// different elements of one slice do not interfere with each other.
		results := make([]any, len(layout))
		var wg sync.WaitGroup
		for i, row := range layout {
			load, ok := blockSources[row.Source]
			if !ok {
				log.Printf("home: block %d: unknown source %q; block hidden", row.ID, row.Source)
				continue
			}
			// Since Go 1.22 each loop iteration has its own i and row, so
			// every goroutine sees its own block, not the last one.
			wg.Go(func() {
				block, err := load(ctx, pool, row)
				if err != nil {
					log.Printf("home: block %d (%s): %v; block hidden", row.ID, row.Source, err)
					return
				}
				results[i] = block
			})
		}
		wg.Wait()

		// Keep the blocks that have something to show. make(..., 0, n) starts
		// empty, so a homepage with no blocks is sent as [] rather than null.
		blocks := make([]any, 0, len(results))
		for _, b := range results {
			if b != nil {
				blocks = append(blocks, b)
			}
		}
		writeJSON(w, http.StatusOK, homeResponse{Blocks: blocks})
	}
}

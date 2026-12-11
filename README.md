# Mimic Marketplace

A game-key marketplace in the style of [eneba.com](https://www.eneba.com), built as a take-home task: browse and search games, compare offers from several sellers, buy with a simulated payment, and receive the keys.

- **Live app:** https://mimic-marketplace-topaz.vercel.app
- **API (behind the app):** https://mimic-marketplace.onrender.com/api/health
- **Repository:** https://github.com/ASriupsa/mimic-marketplace
- **AI chat history:** [CHAT_HISTORY.md](CHAT_HISTORY.md)

> The backend runs on Render's free tier, which sleeps after 15 minutes without traffic. The first request after that can take up to a minute while it wakes; after that the app is fast.

## Trying it

1. Open the homepage, or search from the header (typos are fine: `witchr`, `eldn rign`).
2. Open a game and compare its offers by platform, region, price and seller rating.
3. Add an offer to the cart. The cart works signed out.
4. Continue to checkout. You are asked to sign in or create an account here; the cart comes along.
5. Pay with one of the two test cards:
   - **Test card: payment approved** — the order is paid and the keys are shown.
   - **Test card: payment declined** — nothing is charged and the keys go back on sale.
6. Your keys are on the order page, and every order is listed on your account page.

No real card details are asked for and no money is taken. The keys are made up.

## What is built

| Part of the brief | Where it lives |
|---|---|
| **Store**: all products, filter by platform / region / price, sort, search | `/store` — `backend/store.go`, `frontend/src/pages/StorePage.tsx` |
| **Homepage** from blocks, each filled by the backend | `/` — `backend/home.go`, `frontend/src/pages/HomePage.tsx` |
| **Search** from anywhere, tolerant of typos and partial names | Header box with suggestions; results on `/store?q=` |
| **Product page** with offers from several sellers | `/product/:slug` — `backend/product.go`, `frontend/src/pages/ProductPage.tsx` |
| **Checkout**: cart, simulated payment, keys delivered | `/cart`, `/checkout`, `/orders/:id` — `backend/cart.go`, `checkout.go`, `orders.go` |
| **Authentication**, required for checkout and order history | `/signin`, `/signup`, `/account` — `backend/auth.go`, `session.go` |
| **Eneba styling** | Colours, type and spacing measured from eneba.com, in `frontend/src/index.css` |

## Stack

| | Choice | Why |
|---|---|---|
| Frontend | React 19 + TypeScript, Vite, React Router, TanStack Query | Required React/TypeScript. TanStack Query handles caching, loading states and refetching, so pages contain no hand-written fetch logic. |
| Backend | Go, standard `net/http`, `pgx`, plain SQL, REST/JSON | Go over PHP: static types, one self-contained binary, and very little framework magic, so every request path can be read top to bottom. |
| Database | PostgreSQL 18 with `pg_trgm` | Transactions and row locks for checkout; trigram matching for typo-tolerant search without a separate search service. |
| Hosting | Vercel (frontend), Render (backend, Docker), Neon (Postgres) | All have free tiers. Docker Postgres 18 locally matches Neon's version. |

### How the pieces talk

```
Browser ──► Vercel ──► static React app
               │
               └── /api/* rewritten to ──► Render (Go) ──► Neon (Postgres)
```

The browser only ever talks to the app's own address: Vercel forwards `/api/*` to Render (`frontend/vercel.json`), and locally Vite's dev server does the same (`frontend/vite.config.ts`). Cookies are therefore first-party, and no CORS setup is needed.

## Where the depth went

The brief is broad, so three features got most of the time and the rest was kept deliberately simple.

### Search

One implementation, `GET /api/products?q=`, serves both the header suggestions and the results page.

- A product matches when its name contains the search text, or when its `pg_trgm` `word_similarity` score is high enough. `word_similarity` compares the search with the best-matching part of the name, so `witcher` scores well against "The Witcher 3: Wild Hunt".
- "High enough" is relative: at least 0.35 **and** within 0.25 of the best score for that search. A single fixed threshold cannot both let `eldn rign` find Elden Ring (score 0.38) and stop `elden` from also returning "Elder Scrolls" (0.67, against Elden Ring's 1.0).
- With a search, results are sorted by relevance by default.
- `backend/search_test.go` runs real searches against the database.

### Checkout and keys

Every key belongs to one offer and is `available`, `reserved` or `sold`. Checkout (`backend/checkout.go`) runs in three stages:

1. **Reserve**, in one transaction: lock the buyer's cart row, check the idempotency key, create a `pending` order, and reserve keys with `SELECT … FOR UPDATE SKIP LOCKED`. Two buyers racing for the last key cannot both get it, and neither waits for the other's locks; the loser is told how many are left.
2. **Charge**, outside any transaction, through a `paymentProvider` interface (`backend/payment.go`). A slow payment provider never holds database locks, and a database rollback can never "undo" a charge that already happened.
3. **Finish**: on success the order is paid, the keys are sold and the bought cart lines are removed; on decline the order is failed and the keys are released.

Supporting rules:

- **Idempotency.** The checkout page sends an `Idempotency-Key` header, one per payment attempt. A repeated request (double click, network retry) gets the same order back instead of a second charge. `UNIQUE (user_id, idempotency_key)` backs this up in the database.
- **No key sold twice.** `order_items.key_id` is `UNIQUE`, so even a bug in the code above could not attach one key to two orders.
- **Abandoned reservations.** If the server dies between stages 1 and 3, keys stay reserved. Pending orders older than 15 minutes are expired and their keys released at the start of every checkout.
- **Carts for everyone.** Signed-out visitors get a server-side cart identified by a random token in a cookie (only its SHA-256 is stored). On sign-in it is merged into the user's cart.

`backend/cart_test.go` covers the full HTTP flow, two buyers racing for one key, and expired reservations.

### Server-driven homepage

The homepage layout is data, not frontend code.

- Table `home_blocks` lists blocks by position, each with a `source`, a title and JSON settings.
- `GET /api/home` (`backend/home.go`) fills every block from its source and returns typed blocks: `banner` or `products`.
- Sources today: a banner for one game, **best sellers** (keys sold in the last 30 days, then number of offers), **deals** (cheapest offer at least 20% below the median offer price), and **new releases**.
- Blocks load concurrently and independently: a block that fails, is empty, or names a source the server does not know is logged and left out, so one broken block cannot take down the page.
- The frontend knows only how to draw the two block types and skips any type it does not recognise. Adding a row such as "Under €10" is a new source function and a database row, with no frontend change.

The brief asks for each block's content to come from "its own backend service". Here that is one function per source inside the single Go server, rather than separate deployed services: the same separation, without running and paying for several servers on free tiers.

## Kept thin on purpose

- **Email and password sign-in only.** Passwords are hashed with bcrypt. Sessions are server-side: a random token in an `HttpOnly`, `SameSite=Lax`, `Secure` cookie, with only its SHA-256 stored in the database, valid for 30 days. Sign-out deletes the session row.
- **No seller accounts or dashboard.** Sellers, offers and keys are seed data; the buyer side was the focus.
- **Simulated payment.** Behind the `paymentProvider` interface, so a real provider is one new type implementing `Charge`.
- **Generated covers.** Each game's cover is a gradient generated from its name (`frontend/src/cover.ts`), since publisher artwork and Eneba's logo are not ours to use.

## Known limitations

- **Search:** abbreviations such as `gta` find nothing, because trigrams compare spelling, not meaning. Fixing it would need a keywords or aliases column.
- **Auth:** no rate limiting on sign-in, no password reset, no email verification.
- **Cleanup:** expired sessions and abandoned anonymous carts are never deleted. Stale key reservations are released only when someone next checks out, so until then a game can show slightly less stock than it has.
- **Refunds:** if a payment succeeded but its reservation had already expired, the order is logged loudly as needing a refund. That cannot happen with the instant simulated provider; a real provider would need an actual refund here.
- **Keys** are stored as plain text. A real shop would encrypt them at rest.
- **Homepage numbers** are computed on every request. Fine for a few dozen games; a large catalog would keep them in a table updated on each sale. Deals compare against the median offer price, because the catalog has no publisher list price.
- **Demo stock is finite.** Each offer has 3 to 12 keys, and test purchases on the live site use them up.
- **Migrations** run at server start and assume a single server instance, which is what Render's free tier runs.
- **Tests** need a PostgreSQL database and are run by hand; there is no CI.

## Running locally

Requirements: [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org/) 22, and [Docker](https://www.docker.com/) (for PostgreSQL).

```sh
# 1. Database: PostgreSQL 18 in Docker, on localhost:5432
docker compose up -d

# 2. Backend: applies migrations, loads the demo catalog once, then serves on :8080
cd backend
go run . -seed
go run .

# 3. Frontend, in a second terminal: serves on http://localhost:5173
cd frontend
npm install
npm run dev
```

Open http://localhost:5173. The backend's defaults match `docker-compose.yml`, so no configuration is needed locally. Migrations run automatically every time the server starts. To start over with an empty database: `docker compose down -v`.

### Tests and checks

```sh
cd backend
go vet ./...
go test ./...            # without a database, the database tests are skipped

# With the local database (PowerShell: $env:TEST_DATABASE_URL = "...")
TEST_DATABASE_URL="postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable" go test ./...

cd ../frontend
npm run lint
npm run build            # also type-checks
```

The database tests create their own seller, offer and keys and delete them afterwards; they never buy the demo data's keys.

## Deployment

| Service | Setup |
|---|---|
| **Neon** | A PostgreSQL 18 database. The schema is created by the backend's migrations on first start; the demo data was loaded once with `go run . -seed` pointed at it. |
| **Render** | Web service from `backend/` using its `Dockerfile`. Environment variable `DATABASE_URL` holds the Neon connection string; Render sets `PORT` itself. |
| **Vercel** | Project rooted at `frontend/` (Vite preset). `frontend/vercel.json` forwards `/api/*` to Render and serves `index.html` for every other path, so links such as `/orders/12` work when opened directly. |

A push to `main` redeploys both Render and Vercel.

## API

All responses are JSON. Errors are `{"error": "message"}`. Requests with a body must be sent as `application/json`, which also blocks cross-site form posts.

| Method and path | Purpose |
|---|---|
| `GET /api/health` | Server and database status |
| `GET /api/home` | Homepage blocks, in order |
| `GET /api/filters` | Platforms and regions for the store filters |
| `GET /api/products` | Store and search: `platform`, `region`, `min_price`, `max_price` (cents), `q`, `sort`, `page` |
| `GET /api/products/{slug}` | One game with its offers that have keys in stock |
| `POST /api/auth/signup`, `POST /api/auth/signin`, `POST /api/auth/signout`, `GET /api/auth/me` | Accounts and sessions |
| `GET /api/cart`, `PUT /api/cart/items/{offerID}` | The cart; quantity 0 removes a line |
| `POST /api/checkout` | Pay for the cart. Needs sign-in and an `Idempotency-Key` header |
| `GET /api/orders`, `GET /api/orders/{id}` | Order history; keys are included for paid orders |

## Project layout

```
backend/                     Go API (package main)
  main.go                    server start-up and all routes (newMux)
  store.go product.go        store, search, product page
  home.go                    homepage blocks
  auth.go session.go         accounts and sessions
  cart.go checkout.go        cart, checkout, key reservation
  payment.go orders.go       payment provider, order history
  *_test.go                  tests (database tests need TEST_DATABASE_URL)
  internal/database/         migrations (numbered SQL files), migration runner, seed data
frontend/                    React app
  src/api.ts                 every call to the backend, and the response types
  src/pages/                 one component per page
  src/components/            shared pieces: header, search box, product tile, cover
  src/index.css              design tokens measured from eneba.com
docker-compose.yml           local PostgreSQL
CLAUDE.md                    working notes and the step-by-step plan
```

## How it was built

The project was built in ten reviewed steps (see the commit history), with an AI assistant (Claude Code) writing code in small pieces, each explained and then checked with questions before it was committed. `CLAUDE.md` holds the plan and the decisions made along the way.

The full AI chat history is in [CHAT_HISTORY.md](CHAT_HISTORY.md), in two parts: the planning and study session, where the code was questioned and explained step by step, and the build session that wrote it.

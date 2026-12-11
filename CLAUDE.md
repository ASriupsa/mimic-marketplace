# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Voice

Write in a plain, professional voice. The full chat history of this project is a deliverable read by the hiring team.

## What this is

A take-home task for a job application: a game-key marketplace in the style of eneba.com. The only design reference is the live eneba.com site.

Required parts: Store (browse all products; filter by platform, region, price; sort; search by name), Homepage (built from blocks such as banner, best sellers and deals; each block's content comes from its own backend service, nothing hardcoded in the frontend), Search (from anywhere in the app; tolerates typos and partial names), Product page (details plus offers from several sellers to compare), Checkout (cart, simulated payment, buyer receives the digital key), Authentication (sign-up and sign-in; checkout and order history require it), Eneba styling (colours, typography, spacing, components).

Page flow (from the task brief's diagram): a purchase starts from the Homepage or from Search → Product page → Cart → Checkout → Payment → Order and key. Sign-in is required between Checkout and Payment, not earlier: browsing, product pages and the cart work signed out. Eneba styling applies to every screen. The Store page is not in the diagram but is a required part; it shares its results view with Search. Decided: the cart is stored on the server for signed-out visitors too. An anonymous cart is identified by a random token in a cookie; on sign-in it is merged into the user's cart.

Required stack: React (TypeScript) frontend; PHP or Go backend, REST or GraphQL; any database.

Deliverables, due **Monday 2026-12-14**: GitHub repository, a public free-tier deployment, and the full AI chat history.

## How we work

- The author must be able to explain every line in an interview, and must be able to debug it without AI help. Build step by step.
- **The author is new to Go, TypeScript and React.** The first time a language feature appears (for example `package`, `:=`, `if err != nil`, `defer`, struct tags, type unions, JSX, `useState`, `useEffect`), say what it is and why it is used here, tied to the actual line. Explain each feature once, at its first appearance, not every time it recurs.
- **Write in small pieces, each explained as it is written.** Do not produce all the files and summarise afterwards. For each major part: what it is for, then the code, then how it works. Generated configuration and boilerplate files need only a sentence on what they are for.
- **Comments explain why, not what.** A reader without AI help should find the reasoning behind each non-obvious decision in the file itself.
- Explain any new tool or term in plain words before using it.
- After each step, ask a few short questions to check the step is understood before moving on. Do not commit until the author has reviewed the step.
- Speed matters: finish the core well before the deadline, leaving time for deployment problems and the README.

## Plan (backend: Go, confirmed in step 1)

- Frontend: Vite + React + TypeScript, React Router, TanStack Query. Hosted on Vercel.
- Backend: Go (recommended over PHP: static types, one binary, little framework magic), `net/http` + `pgx` + plain SQL, REST/JSON. Hosted on Render (free tier sleeps after 15 min idle).
- Database: PostgreSQL, with `pg_trgm` for typo-tolerant search. Docker locally, Neon in production.
- Depth goes into three features: search (typo tolerance, partial names, header suggestions), checkout (key reserved in a locking transaction so no key is sold twice; idempotent payment; order history with keys), server-driven homepage (backend returns an ordered list of typed blocks; frontend renders whatever arrives).
- Kept thin, and justified in the README: email/password auth only, no seller dashboard (sellers and offers are seed data), simulated payment behind an interface.
- Styling (step 5): colours, type and spacing measured from eneba.com and kept as CSS variables in `frontend/src/index.css`; font Metropolis (public domain, self-hosted). Eneba's logo and artwork are not used. Decided: product covers are generated in CSS from the slug (`frontend/src/cover.ts`), not publisher artwork.
- Search (step 6): one implementation, `GET /api/products?q=`, used by both the results page (`/store?q=`) and the header suggestions. pg_trgm `word_similarity` with a relative cut-off (min 0.35, within 0.25 of the best score; constants in `backend/store.go`); exact substrings score 1; `relevance` sort is the default with a search. `backend/search_test.go` checks real searches when `TEST_DATABASE_URL` is set. Known limitation for the README: abbreviations such as "gta" do not match (trigrams compare spelling); fixing it would need a keywords/aliases column.
- Product page (step 7): `GET /api/products/{slug}` returns the game and only offers with an available key, cheapest first (then seller rating). The platform/region choice is in the URL and filtered in the browser. `frontend/src/components/Cover.tsx` draws every cover. Database tests share `testPool` (`backend/testdb_test.go`).
- Auth (step 8): email + bcrypt password; server-side sessions (random token in an HttpOnly, SameSite=Lax cookie, its SHA-256 in `sessions`, 30 days). Endpoints under `/api/auth/` (`backend/auth.go`, `backend/session.go`); `currentUser` is how later steps find the signed-in user. Frontend: `useCurrentUser`, `<RequireAuth>`, `/signin` `/signup` `/account`; sign-out is a full page load so no private data stays in memory. Not built (README): rate limiting, password reset, email verification, cleanup of expired sessions.
- Cart and checkout (step 9): carts on the server for users and anonymous browsers (`cart` cookie, merged on sign-in, `backend/cart.go`). Checkout (`backend/checkout.go`) in three stages: reserve keys in one transaction (cart row locked, `FOR UPDATE SKIP LOCKED` on keys, idempotency key checked), charge outside any transaction through the `paymentProvider` interface (`backend/payment.go`, simulated: `test_card` / `test_declined`), then sell or release the keys. Pending orders older than 15 minutes are expired and their keys released at the start of each checkout. `order_items.key_id` is UNIQUE. Orders and keys: `backend/orders.go`, `/orders/:id`, history on `/account`. `newMux` in `main.go` holds all routes, so tests serve the same ones. Tests buy keys from their own fixture offer (`shopFixture`), never the demo data.
- Homepage (step 10): `home_blocks` (migration 0005, which also holds the default layout, since production was seeded before it) lists blocks by position with a `source`, title and jsonb settings. `GET /api/home` (`backend/home.go`) runs each source from `blockSources` concurrently and returns typed blocks (`banner`, `products`); a block that fails, is empty, or has an unknown source is logged and left out. Sources: banner (one game), best sellers (keys sold in 30 days, then offer count), deals (cheapest offer at least 20% below the median offer price), new releases. Frontend: `pages/HomePage.tsx` switches on the block type and skips unknown types.
- Schema changes are numbered SQL migrations in `backend/internal/database/migrations/`, applied automatically at server start. Step 2 created the catalog tables (platforms, regions, products, sellers, offers, keys); the other tables arrive as new migrations in the steps that use them. Demo data: `go run . -seed` (only into an empty catalog).
- Data model draft: products, platforms, regions, sellers, offers (seller + product + platform + region + price), keys (available / reserved / sold), users, carts (belongs to a user or to an anonymous cookie token), cart_items, orders, order_items (records the delivered key), home_blocks.
- Steps: (1) tools, repo, empty Go server and React app talking locally, Postgres in Docker; (2) schema and seed data; (3) deploy the skeleton; (4) Store API and page; (5) Eneba styling; (6) search; (7) product page; (8) auth; (9) cart, checkout, keys, order history; (10) homepage blocks, README with scope reasoning, export chat history.

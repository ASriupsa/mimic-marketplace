// Command backend is the REST API for the marketplace.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"eneba-marketplace/backend/internal/database"
)

func main() {
	// `go run . -seed` loads demo data and exits instead of starting the server.
	seed := flag.Bool("seed", false, "load demo data into an empty database, then exit")
	flag.Parse()

	// Settings come from environment variables so the same binary runs locally
	// and in production (Render sets PORT and DATABASE_URL for us there).
	// The defaults match docker-compose.yml, so local development needs no setup.
	dbURL := getenv("DATABASE_URL", "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable")
	port := getenv("PORT", "8080")

	// A pool keeps a few connections open and lends one to each request, so a
	// request does not pay the cost of opening a fresh connection.
	// pgxpool.New only parses the URL; the first connection is made by the
	// migration step below.
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("invalid DATABASE_URL: %v", err)
	}

	// Migrations run before the server accepts requests, so handlers never meet
	// an older schema than the one they were written for. If the database is
	// down at startup, the process exits; Render restarts it, which retries.
	if err := setUpDatabase(pool, *seed); err != nil {
		log.Fatal(err)
	}
	if *seed {
		log.Print("seed: done")
		return
	}
	// The pool is not closed explicitly: the server runs until the process is
	// killed, and the operating system closes its connections then.
	// (A `defer pool.Close()` here would never run, because log.Fatal exits
	// the program without running deferred calls.)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: newMux(pool, simulatedPayments{}),
		// Without this, a client that opens a connection and never finishes
		// sending headers would hold it open forever.
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("backend listening on http://localhost:%s", port)
	// ListenAndServe blocks for as long as the server runs; it only returns on failure,
	// for example when the port is already taken.
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// newMux maps every API route to its handler. It is a function of its own so
// the tests serve exactly the same routes as the real server.
// payments is the only place the payment provider is chosen (see payment.go).
func newMux(pool *pgxpool.Pool, payments paymentProvider) *http.ServeMux {
	mux := http.NewServeMux()
	// The method in each pattern makes Go answer 405 Method Not Allowed for any other method.
	mux.HandleFunc("GET /api/health", healthHandler(pool))
	mux.HandleFunc("GET /api/filters", filtersHandler(pool))
	mux.HandleFunc("GET /api/home", homeHandler(pool))
	mux.HandleFunc("GET /api/products", productsHandler(pool))
	mux.HandleFunc("GET /api/products/{slug}", productHandler(pool))
	mux.HandleFunc("POST /api/auth/signup", signUpHandler(pool))
	mux.HandleFunc("POST /api/auth/signin", signInHandler(pool))
	mux.HandleFunc("POST /api/auth/signout", signOutHandler(pool))
	mux.HandleFunc("GET /api/auth/me", meHandler(pool))
	mux.HandleFunc("GET /api/cart", cartHandler(pool))
	mux.HandleFunc("PUT /api/cart/items/{offerID}", setCartItemHandler(pool))
	mux.HandleFunc("POST /api/checkout", checkoutHandler(pool, payments))
	mux.HandleFunc("GET /api/orders", ordersHandler(pool))
	mux.HandleFunc("GET /api/orders/{id}", orderHandler(pool))
	return mux
}

// setUpDatabase brings the schema up to date and, if seed is true, loads demo data.
// It is a separate function so that `defer cancel()` runs when setup finishes,
// rather than when main returns (which, for the server, is never).
func setUpDatabase(pool *pgxpool.Pool, seed bool) error {
	// Generous limit: Neon's free tier can take a few seconds to wake up.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := database.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if seed {
		if err := database.Seed(ctx, pool); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	return nil
}

// healthResponse is the JSON body of GET /api/health.
// Fields must start with a capital letter or encoding/json cannot see them;
// the `json:"..."` tags set the lowercase names the frontend reads.
type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// healthHandler reports whether the API is running and can reach the database.
// It takes the pool as a parameter and returns the handler, rather than using a
// global variable, so the handler's dependencies are visible in its signature.
func healthHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Cap the ping at 2 seconds so a dead database gives a fast answer
		// instead of a request that hangs until the browser gives up.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel() // frees the timer as soon as the handler returns

		if err := pool.Ping(ctx); err != nil {
			log.Printf("health: database ping failed: %v", err)
			// 503 tells monitors (and Render's health check) that the service is not usable.
			writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "degraded", Database: "unreachable"})
			return
		}
		writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Database: "ok"})
	}
}

// writeJSON sends v as a JSON response with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	// Headers must be set before WriteHeader: once the status line is sent,
	// later header changes are silently ignored.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// The status is already sent, so all we can do is log the failure.
		log.Printf("writeJSON: %v", err)
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// writeError sends {"error": message}. For server faults, callers pass a generic
// message and log the real error: database details are not for the public.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// getenv returns the environment variable key, or fallback if it is unset or empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

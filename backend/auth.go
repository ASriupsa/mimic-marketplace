package main

import (
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// ---- Sign-up, sign-in, sign-out and "who am I" ----

const (
	minPasswordLength = 8
	// bcrypt reads at most 72 bytes of a password, and Go's bcrypt refuses longer
	// ones rather than silently ignoring the rest. (Lengths here are in bytes:
	// the same as characters for plain English text, fewer characters otherwise.)
	maxPasswordLength = 72
	maxEmailLength    = 254 // the longest address mail servers accept
)

// dummyHash is compared against when sign-in finds no account with the email.
// Without it, "no such email" would answer about 50 ms faster than "wrong
// password" (bcrypt is slow on purpose), and that difference would reveal
// which emails have accounts. Computed once, when the server starts.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not a real password"), bcrypt.DefaultCost)

// credentials is the JSON body of sign-up and sign-in.
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// meResponse is the body of GET /api/auth/me. User is a pointer so that "not
// signed in" can be nil, which encoding/json writes as null.
type meResponse struct {
	User *user `json:"user"`
}

func signUpHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in credentials
		if err := readJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		email, ok := normalizeEmail(in.Email)
		if !ok {
			writeError(w, http.StatusBadRequest, "enter a valid email address")
			return
		}
		if len(in.Password) < minPasswordLength || len(in.Password) > maxPasswordLength {
			writeError(w, http.StatusBadRequest, "password must be 8 to 72 characters")
			return
		}

		// The hash includes a random salt, so two users with the same password
		// still get different hashes. DefaultCost (10) takes about 50 ms.
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("sign-up: hash: %v", err)
			writeError(w, http.StatusInternalServerError, "could not create the account")
			return
		}

		var u user
		err = pool.QueryRow(r.Context(),
			`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email`,
			email, string(hash),
		).Scan(&u.ID, &u.Email)
		// The UNIQUE constraint on email decides "already taken", rather than a
		// SELECT first: two sign-ups racing with the same email cannot both pass.
		// errors.As finds a *pgconn.PgError inside err and stores it in pgErr;
		// 23505 is PostgreSQL's code for a unique violation.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "an account with this email already exists")
			return
		}
		if err != nil {
			log.Printf("sign-up: insert: %v", err)
			writeError(w, http.StatusInternalServerError, "could not create the account")
			return
		}

		if err := startSession(r.Context(), pool, w, r, u.ID); err != nil {
			log.Printf("sign-up: session: %v", err)
			writeError(w, http.StatusInternalServerError, "account created, but signing in failed; please sign in")
			return
		}
		mergeCartAfterSignIn(r, pool, w, u.ID)
		writeJSON(w, http.StatusCreated, u)
	}
}

// mergeCartAfterSignIn moves what this browser put in its cart while signed out
// into the user's cart (see mergeAnonymousCart in cart.go). A failure is only
// logged: the sign-in itself worked, and a cart is no reason to refuse it.
func mergeCartAfterSignIn(r *http.Request, pool *pgxpool.Pool, w http.ResponseWriter, userID int64) {
	if err := mergeAnonymousCart(r.Context(), pool, w, r, userID); err != nil {
		log.Printf("merge cart for user %d: %v", userID, err)
	}
}

func signInHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in credentials
		if err := readJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		// One message for every failure, so the answer never says whether the
		// email has an account.
		const wrong = "email or password is incorrect"

		email, _ := normalizeEmail(in.Email)
		var u user
		var hash string
		err := pool.QueryRow(r.Context(),
			`SELECT id, email, password_hash FROM users WHERE email = $1`, email,
		).Scan(&u.ID, &u.Email, &hash)
		if errors.Is(err, pgx.ErrNoRows) {
			// Spend the same time as a real check (see dummyHash), then refuse.
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(in.Password))
			writeError(w, http.StatusUnauthorized, wrong)
			return
		}
		if err != nil {
			log.Printf("sign-in: lookup: %v", err)
			writeError(w, http.StatusInternalServerError, "could not sign in")
			return
		}
		// CompareHashAndPassword reads the salt and cost from the stored hash,
		// hashes the given password the same way, and compares the results.
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			writeError(w, http.StatusUnauthorized, wrong)
			return
		}

		if err := startSession(r.Context(), pool, w, r, u.ID); err != nil {
			log.Printf("sign-in: session: %v", err)
			writeError(w, http.StatusInternalServerError, "could not sign in")
			return
		}
		mergeCartAfterSignIn(r, pool, w, u.ID)
		writeJSON(w, http.StatusOK, u)
	}
}

func signOutHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := endSession(r.Context(), pool, w, r); err != nil {
			log.Printf("sign-out: %v", err)
			writeError(w, http.StatusInternalServerError, "could not sign out")
			return
		}
		w.WriteHeader(http.StatusNoContent) // success with no body
	}
}

func meHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := currentUser(r.Context(), pool, r)
		if errors.Is(err, errNotSignedIn) {
			writeJSON(w, http.StatusOK, meResponse{User: nil})
			return
		}
		if err != nil {
			log.Printf("me: %v", err)
			writeError(w, http.StatusInternalServerError, "could not check sign-in")
			return
		}
		writeJSON(w, http.StatusOK, meResponse{User: &u}) // & takes the address of u
	}
}

// normalizeEmail trims and lower-cases an address and checks its form.
// It accepts only a bare address ("ann@example.com"), not the
// "Ann <ann@example.com>" form that mail.ParseAddress also understands.
func normalizeEmail(s string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(s))
	if len(email) > maxEmailLength {
		return "", false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", false
	}
	return email, true
}

// readJSON decodes a JSON request body into v.
//
// Requiring the application/json content type is a second guard against
// cross-site requests (SameSite on the cookie is the first): an HTML form on
// another site cannot send that type, and a script on another site can only
// send it after asking the browser's permission (CORS), which we never grant.
func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		return errors.New("send the body as application/json")
	}
	// Caps the body at 64 KB, so a huge upload cannot tie up the server.
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return errors.New("the request body is not valid JSON")
	}
	return nil
}

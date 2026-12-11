package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- Sign-in sessions: a random token in a cookie, its hash in the database ----

const (
	sessionCookieName = "session"
	// Fixed lifetime from sign-in; after it the user signs in again.
	sessionLifetime = 30 * 24 * time.Hour
)

// user is the signed-in account as the rest of the code sees it. The password
// hash is deliberately not part of it, so it can never end up in a response.
type user struct {
	ID    int64  `db:"id" json:"id"`
	Email string `db:"email" json:"email"`
}

// errNotSignedIn means the request has no valid session: no cookie, an unknown
// token, or an expired one. Callers treat all three the same way.
var errNotSignedIn = errors.New("not signed in")

// hashToken returns the SHA-256 hash stored in sessions.token_hash.
// A fast hash is fine here (unlike for passwords): the token is 128 random
// bits, so there is nothing to guess even with unlimited attempts.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token)) // a fixed-size array, [32]byte
	return sum[:]                       // [:] gives a slice of it, which pgx stores as bytea
}

// startSession signs the user in on this browser: it stores a new session and
// sends its token in a cookie. Sign-up and sign-in both end here.
func startSession(ctx context.Context, pool *pgxpool.Pool, w http.ResponseWriter, r *http.Request, userID int64) error {
	// rand.Text returns a random string with 128 bits of randomness from the
	// operating system's secure random source, safe to put in a cookie.
	token := rand.Text()
	expires := time.Now().Add(sessionLifetime)

	_, err := pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hashToken(token), userID, expires)
	if err != nil {
		return err
	}
	http.SetCookie(w, sessionCookie(r, token, expires))
	return nil
}

// endSession deletes this browser's session, if it has one, and tells the
// browser to drop the cookie.
func endSession(ctx context.Context, pool *pgxpool.Pool, w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(sessionCookieName); err == nil {
		if _, err := pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(c.Value)); err != nil {
			return err
		}
	}
	// An expiry in the past makes the browser delete the cookie at once.
	http.SetCookie(w, sessionCookie(r, "", time.Unix(0, 0)))
	return nil
}

// sessionCookie builds the cookie. Each setting closes a specific hole:
//   - HttpOnly: page JavaScript cannot read it, so an injected script cannot steal it.
//   - Secure: only sent over HTTPS. Left off on localhost, where development runs on
//     plain http (some browsers would otherwise refuse to store it).
//   - SameSite=Lax: the browser does not send it with POSTs that another website
//     starts, which blocks cross-site request forgery against our API.
//   - Path=/: sent with every request to this site, not just the URL that set it.
func sessionCookie(r *http.Request, value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   !isLocalhost(r),
		SameSite: http.SameSiteLaxMode,
	}
}

// isLocalhost reports whether the request came to this machine during
// development. Through Vite's proxy the Host header stays "localhost:5173".
func isLocalhost(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host // no port in the header
	}
	return host == "localhost" || host == "127.0.0.1"
}

// currentUser returns the user signed in on this request's browser, or
// errNotSignedIn. Anything that needs a signed-in user starts with this.
func currentUser(ctx context.Context, pool *pgxpool.Pool, r *http.Request) (user, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return user{}, errNotSignedIn // no cookie at all
	}
	rows, err := pool.Query(ctx, `
		SELECT u.id, u.email
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`,
		hashToken(c.Value))
	if err != nil {
		return user{}, err
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[user])
	if errors.Is(err, pgx.ErrNoRows) {
		return user{}, errNotSignedIn // unknown or expired token
	}
	return u, err
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNormalizeEmail(t *testing.T) {
	cases := []struct {
		in   string
		want string // "" means rejected
	}{
		{"ann@example.com", "ann@example.com"},
		{"  Ann@Example.COM ", "ann@example.com"},
		{"not-an-email", ""},
		{"Ann <ann@example.com>", ""}, // a display name is not an address
		{"", ""},
		{strings.Repeat("a", 250) + "@example.com", ""}, // too long
	}
	for _, c := range cases {
		got, ok := normalizeEmail(c.in)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("normalizeEmail(%q) = %q, %v; want %q", c.in, got, ok, c.want)
		}
	}
}

// authClient is a test browser: it talks to a real HTTP server running the
// auth routes and keeps cookies between requests, as a browser would.
type authClient struct {
	t    *testing.T
	pool *pgxpool.Pool // the same database the handlers use
	url  string
	http *http.Client
}

func newAuthClient(t *testing.T) *authClient {
	pool := testPool(t)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/signup", signUpHandler(pool))
	mux.HandleFunc("POST /api/auth/signin", signInHandler(pool))
	mux.HandleFunc("POST /api/auth/signout", signOutHandler(pool))
	mux.HandleFunc("GET /api/auth/me", meHandler(pool))

	// httptest.NewServer listens on 127.0.0.1, so isLocalhost is true and the
	// cookie is not marked Secure: the jar would not send it over plain http otherwise.
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	return &authClient{t: t, pool: pool, url: server.URL, http: &http.Client{Jar: jar}}
}

// post sends a JSON body and returns the response; the caller closes it.
func (c *authClient) post(path, body string) *http.Response {
	c.t.Helper()
	res, err := c.http.Post(c.url+path, "application/json", strings.NewReader(body))
	if err != nil {
		c.t.Fatalf("POST %s: %v", path, err)
	}
	return res
}

// me returns the signed-in email, or "" when GET /api/auth/me says nobody.
func (c *authClient) me() string {
	c.t.Helper()
	res, err := c.http.Get(c.url + "/api/auth/me")
	if err != nil {
		c.t.Fatalf("GET me: %v", err)
	}
	defer res.Body.Close()
	var body meResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		c.t.Fatalf("decode me: %v", err)
	}
	if body.User == nil {
		return ""
	}
	return body.User.Email
}

// expectStatus checks a response's status code and closes it.
func expectStatus(t *testing.T, what string, res *http.Response, want int) {
	t.Helper()
	res.Body.Close()
	if res.StatusCode != want {
		t.Errorf("%s: status %d, want %d", what, res.StatusCode, want)
	}
}

// TestAuthFlow walks through what a visitor does: sign up, sign out, fail to
// sign in, sign in. Needs TEST_DATABASE_URL (see testPool).
func TestAuthFlow(t *testing.T) {
	c := newAuthClient(t)
	// A new address each run, deleted afterwards (sessions go with it, by CASCADE).
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() {
		c.pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email)
	})
	creds := func(email, password string) string {
		return fmt.Sprintf(`{"email": %q, "password": %q}`, email, password)
	}

	if got := c.me(); got != "" {
		t.Fatalf("before sign-up, me = %q; want nobody", got)
	}

	res := c.post("/api/auth/signup", creds(email, "correct horse"))
	cookie := findCookie(res, sessionCookieName)
	expectStatus(t, "sign-up", res, http.StatusCreated)
	if cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("sign-up cookie = %+v; want an HttpOnly, SameSite=Lax session cookie", cookie)
	}
	if got := c.me(); got != email {
		t.Errorf("after sign-up, me = %q; want %q", got, email)
	}

	// The same address in capitals is the same account.
	expectStatus(t, "second sign-up", c.post("/api/auth/signup", creds(strings.ToUpper(email), "another one")), http.StatusConflict)

	expectStatus(t, "sign-out", c.post("/api/auth/signout", ""), http.StatusNoContent)
	if got := c.me(); got != "" {
		t.Errorf("after sign-out, me = %q; want nobody", got)
	}

	expectStatus(t, "wrong password", c.post("/api/auth/signin", creds(email, "wrong horse")), http.StatusUnauthorized)
	expectStatus(t, "unknown email", c.post("/api/auth/signin", creds("nobody@example.com", "correct horse")), http.StatusUnauthorized)
	if got := c.me(); got != "" {
		t.Errorf("after failed sign-ins, me = %q; want nobody", got)
	}

	expectStatus(t, "sign-in", c.post("/api/auth/signin", creds(email, "correct horse")), http.StatusOK)
	if got := c.me(); got != email {
		t.Errorf("after sign-in, me = %q; want %q", got, email)
	}
}

func TestSignUpRejectsBadInput(t *testing.T) {
	c := newAuthClient(t)
	cases := []struct{ name, contentType, body string }{
		{"bad email", "application/json", `{"email": "nope", "password": "long enough"}`},
		{"short password", "application/json", `{"email": "short@example.com", "password": "short"}`},
		{"not JSON", "application/json", `email=a@example.com`},
		{"form content type", "application/x-www-form-urlencoded", `{"email": "form@example.com", "password": "long enough"}`},
	}
	for _, tc := range cases {
		res, err := c.http.Post(c.url+"/api/auth/signup", tc.contentType, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		expectStatus(t, tc.name, res, http.StatusBadRequest)
	}
}

func findCookie(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

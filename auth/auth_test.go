package auth_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/auth"
	"github.com/metruzanca/gothic/auth/gsession"
	"github.com/metruzanca/gothic/gothicest"
	"github.com/metruzanca/gothic/session"
)

type env struct {
	store    *auth.MemoryStore
	sessions *session.Manager
	authn    *auth.Auth
	ts       *gothicest.TestServer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	store := auth.NewMemoryStore()
	sessions := session.NewManager(session.NewMemoryStore(), session.WithSecret([]byte("test-secret")))
	authn := auth.New(
		auth.WithAccounts(store),
		auth.WithPasswords(store),
		auth.WithIdentities(store),
		auth.WithAPIKeys(store),
		auth.WithSessions(gsession.New(sessions)),
		auth.WithThrottle(auth.NewMemoryThrottle(
			auth.WithMaxFailures(3),
			auth.WithThrottleWindow(time.Minute),
			auth.WithLockout(time.Minute),
		)),
		auth.WithAfterLoginPath("/me"),
		auth.WithAfterLogoutPath("/login"),
		auth.WithLoginPath("/login"),
		auth.WithRegisterPath("/register"),
	)

	s := gothic.NewServer(
		gothic.WithLogger(slog.New(slog.DiscardHandler)),
		gothic.WithCSRF(gothic.WithCSRFSecret([]byte("csrf-secret"))),
	)
	s.Use(sessions.Middleware)
	s.Use(authn.LoadSession)
	s.Get("/csrf", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, gothic.CSRFToken(r))
	})
	s.Get("/login", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "login page")
	})
	s.Get("/register", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "register page")
	})
	s.Post("/register", authn.RegisterHandler)
	s.Post("/login", authn.LoginHandler)
	s.Post("/logout", authn.LogoutHandler)
	s.Get("/test/identity", func(w http.ResponseWriter, r *http.Request) {
		identity := auth.Identity{
			Provider:      r.URL.Query().Get("provider"),
			Subject:       r.URL.Query().Get("subject"),
			Email:         r.URL.Query().Get("email"),
			EmailVerified: r.URL.Query().Get("verified") == "1",
			Name:          r.URL.Query().Get("name"),
		}
		account, err := authn.LoginWithIdentity(r, identity)
		if err != nil {
			gothic.WriteError(w, r, gothic.BadRequest(err.Error()))
			return
		}
		_, _ = io.WriteString(w, account.Name)
	})
	s.Handle("/me", authn.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, _ := authn.CurrentAccount(r)
		_, _ = io.WriteString(w, account.Name)
	})))
	s.Handle("/private", authn.RequireSessionRedirect("/login")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "private")
	})))
	s.Handle("/api/me", authn.RequireAPIKey(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, _ := authn.CurrentAccount(r)
		_, _ = io.WriteString(w, account.Name)
	})))
	s.Handle("/api/scoped", authn.RequireAPIKey(authn.RequireScope("read")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "scoped")
	}))))

	ts := gothicest.NewTestServer(t, s)
	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &env{store: store, sessions: sessions, authn: authn, ts: ts}
}

func csrf(t *testing.T, e *env) string {
	t.Helper()
	body := e.ts.Body(e.ts.Get("/csrf"))
	if body == "" {
		t.Fatal("empty csrf token")
	}
	return body
}

func postForm(t *testing.T, ts *gothicest.TestServer, path string, values url.Values) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return ts.Do(req)
}

func register(t *testing.T, e *env, email, name, password string) *http.Response {
	t.Helper()
	return postForm(t, e.ts, "/register", url.Values{
		"email":      {email},
		"name":       {name},
		"password":   {password},
		"csrf_token": {csrf(t, e)},
	})
}

func login(t *testing.T, e *env, email, password string, next string) *http.Response {
	t.Helper()
	values := url.Values{
		"email":      {email},
		"password":   {password},
		"csrf_token": {csrf(t, e)},
	}
	if next != "" {
		values.Set("next", next)
	}
	return postForm(t, e.ts, "/login", values)
}

func TestPasswordHashing(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q", hash)
	}
	if !auth.CheckPassword(hash, "correct horse battery staple") {
		t.Fatal("valid password rejected")
	}
	if auth.CheckPassword(hash, "wrong password") {
		t.Fatal("invalid password accepted")
	}
	if auth.CheckPassword("not-a-hash", "anything") {
		t.Fatal("malformed hash accepted")
	}
	if _, err := auth.HashPassword(""); !errors.Is(err, auth.ErrEmptyPassword) {
		t.Fatalf("empty password error = %v", err)
	}
}

func TestRegisterLoginLogout(t *testing.T) {
	e := newEnv(t)
	res := register(t, e, "ada@example.com", "Ada", "correct horse")
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/me" {
		t.Fatalf("register = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}
	if body := e.ts.Body(e.ts.Get("/me")); body != "Ada" {
		t.Fatalf("me = %q", body)
	}

	res = postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})
	body = e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login" {
		t.Fatalf("logout = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}
	res = e.ts.Get("/me")
	e.ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me after logout = %d", res.StatusCode)
	}
}

func TestRegisterValidation(t *testing.T) {
	e := newEnv(t)

	res := register(t, e, "ada@example.com", "Ada", "short")
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/register?error=weak_password" {
		t.Fatalf("weak password = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}

	res = register(t, e, "not-an-email", "Ada", "correct horse")
	body = e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/register?error=invalid_email" {
		t.Fatalf("invalid email = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}

	register(t, e, "ada@example.com", "Ada", "correct horse")
	res = register(t, e, "ada@example.com", "Ada", "correct horse")
	body = e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/register?error=email_taken" {
		t.Fatalf("duplicate = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	e := newEnv(t)
	register(t, e, "ada@example.com", "Ada", "correct horse")
	postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})

	res := login(t, e, "ada@example.com", "wrong", "")
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?error=invalid_credentials" {
		t.Fatalf("wrong password = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}

	res = login(t, e, "nobody@example.com", "correct horse", "")
	body = e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?error=invalid_credentials" {
		t.Fatalf("unknown user = %d %q\n%s", res.StatusCode, res.Header.Get("Location"), body)
	}

	res = login(t, e, "ada@example.com", "correct horse", "")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/me" {
		t.Fatalf("login = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if body := e.ts.Body(e.ts.Get("/me")); body != "Ada" {
		t.Fatalf("me = %q", body)
	}
}

func TestLoginThrottle(t *testing.T) {
	e := newEnv(t)
	register(t, e, "ada@example.com", "Ada", "correct horse")
	postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})

	for i := 0; i < 3; i++ {
		res := login(t, e, "ada@example.com", "wrong", "")
		e.ts.Body(res)
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("attempt %d = %d", i, res.StatusCode)
		}
	}
	res := login(t, e, "ada@example.com", "wrong", "")
	e.ts.Body(res)
	if res.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("throttled = %d, want 429", res.StatusCode)
	}
	if res.Header.Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
}

func TestSafeNext(t *testing.T) {
	e := newEnv(t)
	register(t, e, "ada@example.com", "Ada", "correct horse")
	postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})

	for _, next := range []string{"https://evil.example", "//evil.example", `/\\evil.example`} {
		res := login(t, e, "ada@example.com", "correct horse", next)
		e.ts.Body(res)
		if got := res.Header.Get("Location"); got != "/me" {
			t.Fatalf("next %q = %q, want /me", next, got)
		}
	}
	res := login(t, e, "ada@example.com", "correct horse", "/settings")
	e.ts.Body(res)
	if got := res.Header.Get("Location"); got != "/settings" {
		t.Fatalf("next = %q", got)
	}
}

func TestRequireSessionRedirect(t *testing.T) {
	e := newEnv(t)
	res := e.ts.Get("/private")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if got := res.Header.Get("Location"); got != "/login?next=%2Fprivate" {
		t.Fatalf("location = %q", got)
	}
}

func TestAPIKey(t *testing.T) {
	e := newEnv(t)
	register(t, e, "ada@example.com", "Ada", "correct horse")
	ctx := context.Background()
	account, err := e.store.AccountByEmail(ctx, "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}

	raw, key, err := e.authn.CreateAPIKey(ctx, account.ID, "cli", []string{"read"}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(raw, "gth_") {
		t.Fatalf("raw = %q", raw)
	}
	if key.Hash != "" {
		t.Fatal("CreateAPIKey leaked a hash")
	}
	keys, err := e.authn.APIKeys(ctx, account.ID)
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys = %#v, %v", keys, err)
	}
	if keys[0].Hash != "" {
		t.Fatal("APIKeys leaked a hash")
	}

	get := func(path, token string) *http.Response {
		req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		return e.ts.Do(req)
	}

	res := get("/api/me", raw)
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusOK || body != "Ada" {
		t.Fatalf("api me = %d %q", res.StatusCode, body)
	}
	res = get("/api/scoped", raw)
	e.ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("scoped = %d", res.StatusCode)
	}

	writeRaw, _, err := e.authn.CreateAPIKey(ctx, account.ID, "writer", []string{"write"}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	res = get("/api/scoped", writeRaw)
	e.ts.Body(res)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("missing scope = %d", res.StatusCode)
	}

	expiredRaw, _, err := e.authn.CreateAPIKey(ctx, account.ID, "expired", []string{"read"}, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	res = get("/api/me", expiredRaw)
	e.ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired = %d", res.StatusCode)
	}

	res = get("/api/me", "not-a-key")
	e.ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad key = %d", res.StatusCode)
	}

	if err := e.authn.RevokeAPIKey(ctx, account.ID, key.ID); err != nil {
		t.Fatal(err)
	}
	res = get("/api/me", raw)
	e.ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked = %d", res.StatusCode)
	}
}

func TestRequireCSRF(t *testing.T) {
	e := newEnv(t)
	s := gothic.NewServer(gothic.WithLogger(slog.New(slog.DiscardHandler)))
	s.Use(e.sessions.Middleware)
	s.Post("/login", e.authn.LoginHandler)
	ts := gothicest.NewTestServer(t, s)

	res := postForm(t, ts, "/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"correct horse"},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500\n%s", res.StatusCode, body)
	}
}

func TestCurrentAccountWithoutSession(t *testing.T) {
	e := newEnv(t)
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+"/csrf", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := e.authn.CurrentAccount(req); ok {
		t.Fatal("anonymous request had an account")
	}
}

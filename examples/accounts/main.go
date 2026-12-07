// Command accounts is a small session and API key example. It uses SQLite for
// accounts and sessions, argon2id password hashes, CSRF-protected forms, and
// server-rendered pages with no client JavaScript.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/auth"
	"github.com/metruzanca/gothic/auth/gsession"
	"github.com/metruzanca/gothic/auth/oauth"
	"github.com/metruzanca/gothic/session"
	_ "modernc.org/sqlite"
)

const (
	demoEmail    = "demo@example.com"
	demoPassword = "gothic-demo"
	apiScope     = "account:read"
)

//go:embed style.css
var styleCSS []byte

type app struct {
	auth  *auth.Auth
	oauth *oauth.Manager
	store *auth.SQLiteStore
}

func main() {
	db, err := openDB(dbPath())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s, err := newServer(db)
	if err != nil {
		log.Fatal(err)
	}
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func dbPath() string {
	if path := os.Getenv("DB_PATH"); path != "" {
		return path
	}
	return ":memory:"
}

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// A single connection keeps an in-memory database shared.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, nil
}

func newServer(db *sql.DB) (*gothic.Server, error) {
	sessionStore, err := session.NewSQLStore(db)
	if err != nil {
		return nil, err
	}
	store, err := auth.NewSQLiteStore(db)
	if err != nil {
		return nil, err
	}

	secret := []byte(os.Getenv("SESSION_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return nil, err
		}
		log.Printf("gothic: SESSION_SECRET is not set, sessions end when the server restarts")
	}

	sessions := session.NewManager(sessionStore, session.WithSecret(secret))
	source := gsession.New(sessions)
	authn := auth.New(
		auth.WithAccounts(store),
		auth.WithPasswords(store),
		auth.WithIdentities(store),
		auth.WithAPIKeys(store),
		auth.WithSessions(source),
		auth.WithAfterLoginPath("/"),
		auth.WithAfterLogoutPath("/login"),
	)
	if err := seed(authn, store); err != nil {
		return nil, err
	}
	oauthn, err := newOAuth(context.Background(), authn, source)
	if err != nil {
		return nil, err
	}
	a := &app{auth: authn, oauth: oauthn, store: store}

	s := gothic.NewServer(
		gothic.WithCSRF(
			gothic.WithCSRFSecret(secret),
			gothic.WithCSRFExempt("/api/"),
		),
	)
	s.Asset("/style.css", styleCSS)
	s.Use(sessions.Middleware)
	s.Use(authn.LoadSession)

	s.Get("/login", a.loginPage)
	s.Post("/login", authn.LoginHandler)
	s.Get("/register", a.registerPage)
	s.Post("/register", authn.RegisterHandler)
	s.Post("/logout", authn.LogoutHandler)
	for _, name := range oauthn.Providers() {
		s.Get("/auth/"+name, oauthn.Begin(name))
		s.Get("/auth/"+name+"/callback", oauthn.Callback(name))
	}

	protected := s.Router().With(authn.RequireSession)
	protected.Post("/keys", a.createKey)
	protected.Post("/keys/revoke", a.revokeKey)
	protected.Post("/identities/unlink", a.unlinkIdentity)
	s.Router().With(authn.RequireSessionRedirect("/login")).Get("/", a.home)

	api := s.Router().With(authn.RequireAPIKey, authn.RequireScope(apiScope))
	api.Get("/api/account", a.apiAccount)
	return s, nil
}

func seed(authn *auth.Auth, store *auth.SQLiteStore) error {
	ctx := context.Background()
	_, err := store.AccountByEmail(ctx, demoEmail)
	if err == nil {
		return nil
	}
	if !errors.Is(err, auth.ErrNotFound) {
		return err
	}
	if _, err := authn.Register(ctx, demoEmail, "Demo", demoPassword); err != nil {
		return err
	}
	log.Printf("gothic: demo account %s / %s", demoEmail, demoPassword)
	return nil
}

func newOAuth(ctx context.Context, authn *auth.Auth, sessions auth.SessionSource) (*oauth.Manager, error) {
	base := strings.TrimRight(os.Getenv("OAUTH_BASE_URL"), "/")
	if base == "" {
		base = "http://localhost:8080"
	}
	providers := make([]*oauth.Provider, 0, 3)
	if id, secret := os.Getenv("GITHUB_CLIENT_ID"), os.Getenv("GITHUB_CLIENT_SECRET"); id != "" && secret != "" {
		providers = append(providers, oauth.GitHub(oauth.Config{
			ClientID:     id,
			ClientSecret: secret,
			RedirectURL:  base + "/auth/github/callback",
		}))
	}
	if id, secret := os.Getenv("DISCORD_CLIENT_ID"), os.Getenv("DISCORD_CLIENT_SECRET"); id != "" && secret != "" {
		providers = append(providers, oauth.Discord(oauth.Config{
			ClientID:     id,
			ClientSecret: secret,
			RedirectURL:  base + "/auth/discord/callback",
		}))
	}
	if id, secret := os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"); id != "" && secret != "" {
		google, err := oauth.Google(ctx, oauth.Config{
			ClientID:     id,
			ClientSecret: secret,
			RedirectURL:  base + "/auth/google/callback",
		})
		if err != nil {
			return nil, err
		}
		providers = append(providers, google)
	}
	return oauth.New(authn,
		oauth.WithSessions(sessions),
		oauth.WithProviders(providers...),
		oauth.WithAfterLogin("/"),
		oauth.WithAfterLink("/"),
		oauth.WithLoginPath("/login"),
	), nil
}

func (a *app) loginPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.auth.CurrentAccount(r); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	var body strings.Builder
	body.WriteString(`<main class="card"><p class="eyebrow">Accounts</p><h1>Sign in</h1>`)
	writeError(&body, r.URL.Query().Get("error"))
	body.WriteString(`<form method="post" action="/login">`)
	writeCSRF(&body, r)
	body.WriteString(`<input type="hidden" name="next" value="`)
	body.WriteString(html.EscapeString(r.URL.Query().Get("next")))
	body.WriteString(`"><label>Email<input type="email" name="email" autocomplete="username"></label>`)
	body.WriteString(`<label>Password<input type="password" name="password" autocomplete="current-password"></label>`)
	body.WriteString(`<button type="submit">Sign in</button></form>`)
	writeLoginProviders(&body, a.oauth, r.URL.Query().Get("next"))
	body.WriteString(`<p class="hint">No account? <a href="/register">Create one</a>. Demo: ` + demoEmail + ` / ` + demoPassword + `</p></main>`)
	writePage(w, r, http.StatusOK, "Sign in", body.String())
}

func (a *app) registerPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.auth.CurrentAccount(r); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	var body strings.Builder
	body.WriteString(`<main class="card"><p class="eyebrow">Accounts</p><h1>Create account</h1>`)
	writeError(&body, r.URL.Query().Get("error"))
	body.WriteString(`<form method="post" action="/register">`)
	writeCSRF(&body, r)
	body.WriteString(`<label>Name<input name="name" autocomplete="name"></label>`)
	body.WriteString(`<label>Email<input type="email" name="email" autocomplete="username"></label>`)
	body.WriteString(`<label>Password<input type="password" name="password" autocomplete="new-password"></label>`)
	body.WriteString(`<button type="submit">Create account</button></form>`)
	writeLoginProviders(&body, a.oauth, "/")
	body.WriteString(`<p class="hint">Already registered? <a href="/login">Sign in</a>.</p></main>`)
	writePage(w, r, http.StatusOK, "Create account", body.String())
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	account, ok := a.auth.CurrentAccount(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	keys, err := a.auth.APIKeys(r.Context(), account.ID)
	if err != nil {
		gothic.WriteError(w, r, gothic.Internal("internal server error", err))
		return
	}

	var body strings.Builder
	body.WriteString(`<main class="card wide"><p class="eyebrow">Signed in</p><h1>Hello, `)
	body.WriteString(html.EscapeString(account.Name))
	body.WriteString(`</h1><p class="muted">`)
	body.WriteString(html.EscapeString(account.Email))
	body.WriteString(`</p>`)
	writeError(&body, r.URL.Query().Get("error"))

	if raw := popNewKey(r); raw != "" {
		body.WriteString(`<p class="success">New API key, shown once:</p><code class="secret">`)
		body.WriteString(html.EscapeString(raw))
		body.WriteString(`</code><p class="hint">Send it as <code>Authorization: Bearer &lt;key&gt;</code> to <code>/api/account</code>.</p>`)
	}

	identities, err := a.auth.Identities(r.Context(), account.ID)
	if err != nil {
		gothic.WriteError(w, r, gothic.Internal("internal server error", err))
		return
	}
	writeIdentitySection(&body, r, a.oauth, identities)

	body.WriteString(`<h2>API keys</h2>`)
	if len(keys) == 0 {
		body.WriteString(`<p class="muted">No keys yet.</p>`)
	} else {
		body.WriteString(`<div class="keys">`)
		for _, key := range keys {
			body.WriteString(`<div class="key"><div><strong>`)
			body.WriteString(html.EscapeString(key.Name))
			body.WriteString(`</strong><br><code>`)
			body.WriteString(html.EscapeString(key.Prefix))
			body.WriteString(`…</code> <span class="muted">`)
			body.WriteString(html.EscapeString(strings.Join(key.Scopes, ", ")))
			body.WriteString(`</span></div><form method="post" action="/keys/revoke">`)
			writeCSRF(&body, r)
			body.WriteString(`<input type="hidden" name="id" value="`)
			body.WriteString(html.EscapeString(key.ID))
			body.WriteString(`"><button class="danger" type="submit">Revoke</button></form></div>`)
		}
		body.WriteString(`</div>`)
	}

	body.WriteString(`<h2>Create a key</h2><form method="post" action="/keys">`)
	writeCSRF(&body, r)
	body.WriteString(`<label>Name<input name="name" placeholder="laptop"></label>`)
	body.WriteString(`<label>Scopes<input name="scopes" value="` + apiScope + `"></label>`)
	body.WriteString(`<button type="submit">Create key</button></form>`)
	body.WriteString(`<form method="post" action="/logout">`)
	writeCSRF(&body, r)
	body.WriteString(`<button class="secondary" type="submit">Sign out</button></form></main>`)
	writePage(w, r, http.StatusOK, "Account", body.String())
}

func (a *app) createKey(w http.ResponseWriter, r *http.Request) {
	account, ok := a.auth.CurrentAccount(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		gothic.WriteError(w, r, gothic.BadRequest("invalid form data"))
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		name = "default"
	}
	scopes := splitScopes(r.PostForm.Get("scopes"))
	raw, _, err := a.auth.CreateAPIKey(r.Context(), account.ID, name, scopes, time.Time{})
	if err != nil {
		gothic.WriteError(w, r, gothic.Internal("cannot create api key", err))
		return
	}
	if sess := session.Get(r); sess != nil {
		sess.Set("new_api_key", raw)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) revokeKey(w http.ResponseWriter, r *http.Request) {
	account, ok := a.auth.CurrentAccount(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		gothic.WriteError(w, r, gothic.BadRequest("invalid form data"))
		return
	}
	if err := a.auth.RevokeAPIKey(r.Context(), account.ID, r.PostForm.Get("id")); err != nil && !errors.Is(err, auth.ErrNotFound) {
		gothic.WriteError(w, r, gothic.Internal("cannot revoke api key", err))
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) unlinkIdentity(w http.ResponseWriter, r *http.Request) {
	account, ok := a.auth.CurrentAccount(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		gothic.WriteError(w, r, gothic.BadRequest("invalid form data"))
		return
	}
	ctx := r.Context()
	identities, err := a.auth.Identities(ctx, account.ID)
	if err != nil {
		gothic.WriteError(w, r, gothic.Internal("cannot list identities", err))
		return
	}
	if len(identities) <= 1 {
		if _, err := a.store.PasswordHash(ctx, account.ID); err != nil {
			http.Redirect(w, r, "/?error=last_login", http.StatusSeeOther)
			return
		}
	}
	if err := a.auth.UnlinkIdentity(ctx, account.ID, r.PostForm.Get("provider"), r.PostForm.Get("subject")); err != nil && !errors.Is(err, auth.ErrNotFound) {
		gothic.WriteError(w, r, gothic.Internal("cannot unlink identity", err))
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) apiAccount(w http.ResponseWriter, r *http.Request) {
	principal, ok := a.auth.CurrentPrincipal(r)
	if !ok {
		gothic.WriteError(w, r, gothic.Unauthorized("api key required"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":     principal.Account.ID,
		"email":  principal.Account.Email,
		"name":   principal.Account.Name,
		"scopes": principal.Scopes,
	})
}

func splitScopes(value string) []string {
	parts := strings.Split(value, ",")
	scopes := make([]string, 0, len(parts))
	for _, part := range parts {
		if scope := strings.TrimSpace(part); scope != "" {
			scopes = append(scopes, scope)
		}
	}
	if len(scopes) == 0 {
		return []string{apiScope}
	}
	return scopes
}

func popNewKey(r *http.Request) string {
	sess := session.Get(r)
	if sess == nil {
		return ""
	}
	raw := sess.GetString("new_api_key")
	if raw != "" {
		sess.Delete("new_api_key")
	}
	return raw
}

func writeLoginProviders(body *strings.Builder, manager *oauth.Manager, next string) {
	names := manager.Providers()
	if len(names) == 0 {
		return
	}
	body.WriteString(`<p class="muted provider-hint">Or continue with</p><div class="providers">`)
	for _, name := range names {
		body.WriteString(`<a class="provider" href="/auth/`)
		body.WriteString(url.PathEscape(name))
		body.WriteString(`?next=`)
		body.WriteString(url.QueryEscape(next))
		body.WriteString(`">`)
		body.WriteString(html.EscapeString(providerLabel(name)))
		body.WriteString(`</a>`)
	}
	body.WriteString(`</div>`)
}

func writeIdentitySection(body *strings.Builder, r *http.Request, manager *oauth.Manager, identities []auth.Identity) {
	names := manager.Providers()
	if len(names) == 0 && len(identities) == 0 {
		return
	}
	linked := make(map[string]bool, len(identities))
	body.WriteString(`<h2>Sign-in methods</h2><div class="keys">`)
	for _, identity := range identities {
		linked[identity.Provider] = true
		body.WriteString(`<div class="key"><div><strong>`)
		body.WriteString(html.EscapeString(providerLabel(identity.Provider)))
		body.WriteString(`</strong><br><span class="muted">`)
		label := identity.Email
		if label == "" {
			label = identity.Subject
		}
		body.WriteString(html.EscapeString(label))
		body.WriteString(`</span></div><form method="post" action="/identities/unlink">`)
		writeCSRF(body, r)
		body.WriteString(`<input type="hidden" name="provider" value="`)
		body.WriteString(html.EscapeString(identity.Provider))
		body.WriteString(`"><input type="hidden" name="subject" value="`)
		body.WriteString(html.EscapeString(identity.Subject))
		body.WriteString(`"><button class="danger" type="submit">Unlink</button></form></div>`)
	}
	for _, name := range names {
		if linked[name] {
			continue
		}
		body.WriteString(`<div class="key"><div><strong>`)
		body.WriteString(html.EscapeString(providerLabel(name)))
		body.WriteString(`</strong><br><span class="muted">Not connected</span></div><a class="button-link" href="/auth/`)
		body.WriteString(url.PathEscape(name))
		body.WriteString(`?link=1&next=/">Connect</a></div>`)
	}
	body.WriteString(`</div>`)
}

func providerLabel(name string) string {
	switch name {
	case "google":
		return "Google"
	case "github":
		return "GitHub"
	case "discord":
		return "Discord"
	case "":
		return ""
	default:
		return strings.ToUpper(name[:1]) + name[1:]
	}
}

func writeError(body *strings.Builder, code string) {
	message := authErrorMessage(code)
	if message == "" {
		return
	}
	body.WriteString(`<p class="error">`)
	body.WriteString(html.EscapeString(message))
	body.WriteString(`</p>`)
}

func authErrorMessage(code string) string {
	switch code {
	case "invalid_credentials":
		return "That email and password do not match."
	case "email_taken":
		return "That email is already registered."
	case "weak_password":
		return "Use at least 8 characters."
	case "invalid_email":
		return "Enter a valid email address."
	case "invalid_form":
		return "The form could not be read."
	case "rate_limited":
		return "Too many attempts. Wait a minute and try again."
	case "account_exists":
		return "An account with that email already exists. Sign in with your password, then connect the provider from your account page."
	case "identity_taken":
		return "That provider is already connected to another account."
	case "last_login":
		return "Connect another sign-in method before disconnecting this one."
	case "oauth_access_denied":
		return "Sign in was cancelled."
	case "oauth_state_missing", "oauth_state_invalid", "oauth_state_mismatch", "oauth_state_expired":
		return "The sign-in request expired. Try again."
	case "oauth_exchange_failed", "oauth_profile_failed", "oauth_login_failed", "oauth_link_failed", "oauth_session_changed":
		return "The provider could not complete sign in. Try again."
	default:
		return ""
	}
}

func writeCSRF(body *strings.Builder, r *http.Request) {
	body.WriteString(`<input type="hidden" name="csrf_token" value="`)
	body.WriteString(html.EscapeString(gothic.CSRFToken(r)))
	body.WriteString(`">`)
}

func writePage(w http.ResponseWriter, r *http.Request, status int, title, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	doc := gothic.Document{
		Title:       title,
		Description: "Session, API key, and password example for gothic.",
		Styles:      []string{"/style.css"},
	}
	_ = gothic.WriteDocument(w, r, doc, gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, body)
		return err
	}))
}

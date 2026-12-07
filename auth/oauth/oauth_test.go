package oauth_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/auth"
	"github.com/metruzanca/gothic/auth/gsession"
	"github.com/metruzanca/gothic/auth/oauth"
	"github.com/metruzanca/gothic/gothicest"
	"github.com/metruzanca/gothic/session"
)

type env struct {
	store   *auth.MemoryStore
	authn   *auth.Auth
	manager *oauth.Manager
	current *auth.Identity
	ts      *gothicest.TestServer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	store := auth.NewMemoryStore()
	sessions := session.NewManager(session.NewMemoryStore(), session.WithSecret([]byte("test-secret")))
	authn := auth.New(
		auth.WithAccounts(store),
		auth.WithPasswords(store),
		auth.WithIdentities(store),
		auth.WithSessions(gsession.New(sessions)),
	)
	current := &auth.Identity{
		Subject:       "subject-1",
		Email:         "ada@example.com",
		EmailVerified: true,
		Name:          "Ada",
	}
	provider := &oauth.Provider{
		Name: "fake",
		OAuth2: oauth2.Config{
			ClientID:    "client",
			RedirectURL: "http://example.com/auth/fake/callback",
			Scopes:      []string{"openid", "email"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://provider.example/auth",
				TokenURL: "https://provider.example/token",
			},
		},
		Exchange: func(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
			if code != "code-1" {
				return nil, errors.New("bad code")
			}
			return &oauth2.Token{AccessToken: "token"}, nil
		},
		Fetch: func(ctx context.Context, client *http.Client, token *oauth2.Token, idToken *oidc.IDToken) (auth.Identity, error) {
			return *current, nil
		},
	}
	manager := oauth.New(authn,
		oauth.WithSessions(gsession.New(sessions)),
		oauth.WithProvider(provider),
		oauth.WithAfterLogin("/home"),
		oauth.WithAfterLink("/account"),
		oauth.WithLoginPath("/login"),
	)

	s := gothic.NewServer(gothic.WithLogger(slog.New(slog.DiscardHandler)))
	s.Use(sessions.Middleware)
	s.Use(authn.LoadSession)
	s.Get("/login", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "login")
	})
	s.Get("/home", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "home")
	})
	s.Get("/account", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "account")
	})
	s.Handle("/me", authn.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, _ := authn.CurrentAccount(r)
		_, _ = io.WriteString(w, account.Name)
	})))
	s.Get("/auth/fake", manager.Begin("fake"))
	s.Get("/auth/fake/callback", manager.Callback("fake"))
	s.Get("/test/login", func(w http.ResponseWriter, r *http.Request) {
		if err := authn.StartSession(r, r.URL.Query().Get("account")); err != nil {
			gothic.WriteError(w, r, gothic.Internal("cannot start session", err))
			return
		}
		_, _ = io.WriteString(w, "ok")
	})

	ts := gothicest.NewTestServer(t, s)
	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &env{store: store, authn: authn, manager: manager, current: current, ts: ts}
}

func begin(t *testing.T, e *env, query string) (string, *http.Response) {
	t.Helper()
	res := e.ts.Get("/auth/fake" + query)
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("begin = %d", res.StatusCode)
	}
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := location.Query().Get("state")
	if state == "" {
		t.Fatal("missing state")
	}
	return state, res
}

func callback(t *testing.T, e *env, state, code string) *http.Response {
	t.Helper()
	return e.ts.Get("/auth/fake/callback?state=" + url.QueryEscape(state) + "&code=" + url.QueryEscape(code))
}

func TestBeginAndCallback(t *testing.T) {
	e := newEnv(t)
	res := e.ts.Get("/auth/fake?next=%2Fwelcome")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("begin = %d", res.StatusCode)
	}
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if location.Host != "provider.example" || location.Path != "/auth" {
		t.Fatalf("authorization url = %q", location)
	}
	query := location.Query()
	state := query.Get("state")
	if state == "" || query.Get("code_challenge") == "" || query.Get("code_challenge_method") != "S256" {
		t.Fatalf("pkce params = %v", query)
	}
	if query.Get("redirect_uri") != "http://example.com/auth/fake/callback" {
		t.Fatalf("redirect_uri = %q", query.Get("redirect_uri"))
	}
	if !strings.Contains(query.Get("scope"), "email") {
		t.Fatalf("scope = %q", query.Get("scope"))
	}

	res = callback(t, e, state, "code-1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/welcome" {
		t.Fatalf("callback = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if body := e.ts.Body(e.ts.Get("/me")); body != "Ada" {
		t.Fatalf("me = %q", body)
	}
	ctx := context.Background()
	account, err := e.store.AccountByEmail(ctx, "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	identities, err := e.authn.Identities(ctx, account.ID)
	if err != nil || len(identities) != 1 || identities[0].Provider != "fake" {
		t.Fatalf("identities = %#v %v", identities, err)
	}
}

func TestCallbackRejectsBadState(t *testing.T) {
	e := newEnv(t)
	state, _ := begin(t, e, "")
	res := callback(t, e, "wrong", "code-1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?error=oauth_state_mismatch" {
		t.Fatalf("bad state = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	res = callback(t, e, state, "code-1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?error=oauth_state_missing" {
		t.Fatalf("reused state = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestCallbackDoesNotLinkByEmail(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.authn.Register(ctx, "bob@example.com", "Bob", "correct horse"); err != nil {
		t.Fatal(err)
	}
	account, err := e.store.AccountByEmail(ctx, "bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	*e.current = auth.Identity{Subject: "other", Email: "bob@example.com", EmailVerified: true, Name: "Bob"}
	state, _ := begin(t, e, "")
	res := callback(t, e, state, "code-1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?error=account_exists" {
		t.Fatalf("conflict = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	identities, err := e.authn.Identities(ctx, account.ID)
	if err != nil || len(identities) != 0 {
		t.Fatalf("identities = %#v %v", identities, err)
	}
}

func TestLinkIdentity(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	account, err := e.authn.Register(ctx, "ada@example.com", "Ada", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	res := e.ts.Get("/test/login?account=" + url.QueryEscape(account.ID))
	e.ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("test login = %d", res.StatusCode)
	}

	state, res := begin(t, e, "?link=1&next=%2Faccount")
	if res.Header.Get("Location") == "" {
		t.Fatal("missing authorization redirect")
	}
	res = callback(t, e, state, "code-1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/account" {
		t.Fatalf("link callback = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	identities, err := e.authn.Identities(ctx, account.ID)
	if err != nil || len(identities) != 1 || identities[0].Provider != "fake" {
		t.Fatalf("identities = %#v %v", identities, err)
	}
}

func TestBeginLinkRequiresSession(t *testing.T) {
	e := newEnv(t)
	res := e.ts.Get("/auth/fake?link=1")
	e.ts.Body(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("begin link = %d", res.StatusCode)
	}
	if got := res.Header.Get("Location"); got != "/login?next=%2Fauth%2Ffake%3Flink%3D1" {
		t.Fatalf("location = %q", got)
	}
}

func TestProviders(t *testing.T) {
	e := newEnv(t)
	providers := e.manager.Providers()
	if len(providers) != 1 || providers[0] != "fake" {
		t.Fatalf("providers = %#v", providers)
	}
}

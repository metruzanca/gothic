package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/metruzanca/gothic/auth"
)

func TestLoginWithIdentity(t *testing.T) {
	e := newEnv(t)
	res := e.ts.Get("/test/identity?provider=github&subject=1&email=Ada%40Example.com&verified=1&name=Ada")
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusOK || body != "Ada" {
		t.Fatalf("identity login = %d %q", res.StatusCode, body)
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
	if err != nil || len(identities) != 1 {
		t.Fatalf("identities = %#v %v", identities, err)
	}
	if identities[0].Provider != "github" || identities[0].Subject != "1" || !identities[0].EmailVerified {
		t.Fatalf("identity = %#v", identities[0])
	}

	postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})
	res = e.ts.Get("/test/identity?provider=github&subject=1&email=ada%40example.com&verified=1&name=Ada")
	e.ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("second login = %d", res.StatusCode)
	}
	again, err := e.store.AccountByEmail(ctx, "ada@example.com")
	if err != nil || again.ID != account.ID {
		t.Fatalf("second login account = %#v %v", again, err)
	}
}

func TestLoginWithIdentityDoesNotLinkByEmail(t *testing.T) {
	e := newEnv(t)
	register(t, e, "bob@example.com", "Bob", "correct horse")
	ctx := context.Background()
	account, err := e.store.AccountByEmail(ctx, "bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	postForm(t, e.ts, "/logout", url.Values{"csrf_token": {csrf(t, e)}})

	res := e.ts.Get("/test/identity?provider=github&subject=2&email=bob%40example.com&verified=1&name=Bob")
	body := e.ts.Body(res)
	if res.StatusCode != http.StatusBadRequest || !strings.Contains(body, "email already registered") {
		t.Fatalf("conflict = %d\n%s", res.StatusCode, body)
	}
	identities, err := e.authn.Identities(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(identities) != 0 {
		t.Fatalf("identity was auto-linked: %#v", identities)
	}
}

func TestLoginWithIdentityUnverifiedEmail(t *testing.T) {
	e := newEnv(t)
	res := e.ts.Get("/test/identity?provider=discord&subject=3&email=ada%40example.com&verified=0&name=Ada")
	e.ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("identity login = %d", res.StatusCode)
	}
	ctx := context.Background()
	identity, err := e.store.IdentityByProviderSubject(ctx, "discord", "3")
	if err != nil {
		t.Fatal(err)
	}
	account, err := e.store.AccountByID(ctx, identity.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	if account.Email != "" {
		t.Fatalf("account email = %q, want empty", account.Email)
	}
	if identity.Email != "ada@example.com" || identity.EmailVerified {
		t.Fatalf("identity = %#v", identity)
	}
}

func TestLinkIdentity(t *testing.T) {
	e := newEnv(t)
	register(t, e, "ada@example.com", "Ada", "correct horse")
	ctx := context.Background()
	account, err := e.store.AccountByEmail(ctx, "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	identity, err := e.authn.LinkIdentity(ctx, account.ID, auth.Identity{
		Provider:      "github",
		Subject:       "1",
		Email:         "ada@example.com",
		EmailVerified: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if identity.AccountID != account.ID {
		t.Fatalf("identity account = %q", identity.AccountID)
	}
	if _, err := e.authn.LinkIdentity(ctx, account.ID, auth.Identity{Provider: "github", Subject: "1"}); !errors.Is(err, auth.ErrIdentityTaken) {
		t.Fatalf("duplicate link error = %v", err)
	}
	identities, err := e.authn.Identities(ctx, account.ID)
	if err != nil || len(identities) != 1 {
		t.Fatalf("identities = %#v %v", identities, err)
	}
	if err := e.authn.UnlinkIdentity(ctx, account.ID, "github", "1"); err != nil {
		t.Fatal(err)
	}
	if err := e.authn.UnlinkIdentity(ctx, account.ID, "github", "1"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("missing unlink error = %v", err)
	}
}

func TestMemoryStoreIdentity(t *testing.T) {
	store := auth.NewMemoryStore()
	ctx := context.Background()
	if _, err := store.CreateAccountWithIdentity(ctx, auth.NewAccount{Email: "ada@example.com", Name: "Ada"}, auth.Identity{
		Provider: "github", Subject: "1", Email: "ada@example.com", EmailVerified: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateAccountWithIdentity(ctx, auth.NewAccount{Email: "ada@example.com"}, auth.Identity{
		Provider: "google", Subject: "2",
	}); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("duplicate email error = %v", err)
	}
	if _, err := store.CreateAccountWithIdentity(ctx, auth.NewAccount{Email: "other@example.com"}, auth.Identity{
		Provider: "github", Subject: "1",
	}); !errors.Is(err, auth.ErrIdentityTaken) {
		t.Fatalf("duplicate identity error = %v", err)
	}
	account, err := store.CreateAccountWithIdentity(ctx, auth.NewAccount{}, auth.Identity{
		Provider: "bluesky", Subject: "did:plc:example",
	})
	if err != nil {
		t.Fatal(err)
	}
	if account.Email != "" {
		t.Fatalf("account email = %q", account.Email)
	}
}

# gothic/auth

Optional authentication for gothic: accounts, argon2id passwords, server
sessions, scoped API keys, and OAuth 2.0 or OpenID Connect providers. The module
owns no database and ships no UI. It depends on core gothic for HTTP errors, on
`gothic/session` through the `gsession` adapter, and on `golang.org/x/oauth2` and
`github.com/coreos/go-oidc/v3` for the `auth/oauth` subpackage.

```sh
go get github.com/metruzanca/gothic/auth
```

## Use

```go
store, err := auth.NewSQLiteStore(db) // creates the gothic_* tables
sessions := session.NewManager(
	session.NewSQLStore(db),
	session.WithSecret(secret),
	session.WithSecure(true),
)
authn := auth.New(
	auth.WithAccounts(store),
	auth.WithPasswords(store),
	auth.WithAPIKeys(store),
	auth.WithSessions(gsession.New(sessions)),
)

s := gothic.NewServer(gothic.WithCSRF(
	gothic.WithCSRFSecret(secret),
	gothic.WithCSRFExempt("/api/"),
))
s.Use(sessions.Middleware)
s.Use(authn.LoadSession)
```

The app mounts the routes:

```go
s.Post("/register", authn.RegisterHandler)
s.Post("/login", authn.LoginHandler)
s.Post("/logout", authn.LogoutHandler)

s.Router().With(authn.RequireSessionRedirect("/login")).Get("/", home)
s.Router().With(authn.RequireAPIKey, authn.RequireScope("account:read")).
	Get("/api/account", apiAccount)
```

The handlers expect a form with `email`, `password`, `name`, and `next`, plus
the `csrf_token` hidden field. They redirect on success and on validation
errors (`?error=weak_password`, `?error=email_taken`, and so on). GET pages are
yours; the package ships no HTML.

## Accounts and credentials

- **Account**: a local user with an optional unique email.
- **Credential**: a secret that authenticates an account, such as a password or
  an API key.
- **Identity**: a link to an external provider, keyed by provider and subject.

```go
account, err := authn.Register(ctx, "ada@example.com", "Ada", "correct horse")
account, err = authn.Login(r, "ada@example.com", "correct horse")
err = authn.Logout(r)
account, ok := authn.CurrentAccount(r)
```

`Register` hashes with argon2id and stores the account and password in one
operation. `Login` applies the throttle, regenerates the session, and stores
the account ID. Unknown emails run a dummy hash so response time does not
reveal whether an account exists.

## Guards

- `LoadSession` loads the account when a session exists. It never rejects.
- `RequireSession` rejects anonymous and API key requests with 401.
- `RequireSessionRedirect(loginPath)` redirects browsers with `?next=`.
- `RequireAPIKey` accepts `Authorization: Bearer gth_...`.
- `RequireScope(scope)` rejects API keys without the scope. `*` grants all.

## API keys

```go
raw, key, err := authn.CreateAPIKey(ctx, account.ID, "laptop", []string{"account:read"}, time.Time{})
keys, err := authn.APIKeys(ctx, account.ID)
err = authn.RevokeAPIKey(ctx, account.ID, key.ID)
```

`raw` is returned once. The store keeps only a SHA-256 hash. Keys start with
`gth_` and are sent as Bearer tokens. A zero `expiresAt` means never. Scopes
are free-form strings with exact matching plus `*`. `APIKeys` never returns
hashes.

API routes must be CSRF-exempt when core CSRF is enabled, because Bearer
clients cannot fetch a token:

```go
gothic.WithCSRF(gothic.WithCSRFExempt("/api/"))
```

## OAuth and OIDC

`auth/oauth` runs the authorization code flow with state, PKCE, and an OIDC
nonce. Provider tokens are discarded after the profile fetch.

```go
authn := auth.New(
	auth.WithAccounts(store),
	auth.WithPasswords(store),
	auth.WithIdentities(store),
	auth.WithSessions(gsession.New(sessions)),
)
oauthn := oauth.New(authn,
	oauth.WithSessions(gsession.New(sessions)),
	oauth.WithProvider(oauth.GitHub(oauth.Config{
		ClientID:     id,
		ClientSecret: secret,
		RedirectURL:  "https://app.example.com/auth/github/callback",
	})),
	oauth.WithAfterLogin("/"),
	oauth.WithAfterLink("/account"),
)

s.Get("/auth/github", oauthn.Begin("github"))
s.Get("/auth/github/callback", oauthn.Callback("github"))
```

Google and generic OIDC use discovery, so their constructors return an error:

```go
google, err := oauth.Google(ctx, oauth.Config{ /* ... */ })
provider, err := oauth.OIDC(ctx, oauth.OIDCConfig{
	Issuer:       "https://issuer.example.com",
	ClientID:     id,
	ClientSecret: secret,
	RedirectURL:  redirect,
})
```

Presets are `oauth.Google`, `oauth.GitHub`, `oauth.Discord`, and `oauth.OIDC`.
Default scopes are `openid email profile` for OIDC, `read:user user:email` for
GitHub, and `identify email` for Discord.

Behavior:

- An existing `(provider, subject)` identity signs in its account.
- A new identity creates an account. The account email is set only when the
  provider reports a verified email; the claim still lives on the identity.
- If the email already belongs to an account, the callback redirects with
  `?error=account_exists`. It never auto-links. Sign in with the existing
  method, then connect the provider from the account page.
- `?link=1` on `Begin` links the identity to the signed-in account. The callback
  redirects with `?error=identity_taken` when the identity belongs elsewhere.

Transient flow state lives in the gothic session under `gothic_oauth`, so one
flow runs at a time per session. The callback is a GET; the state value protects
it. Provider errors redirect to the login path with `?error=oauth_<code>`.

## Stores

```go
type AccountStore interface {
	AccountByID(ctx context.Context, id string) (Account, error)
	AccountByEmail(ctx context.Context, email string) (Account, error)
}

type PasswordStore interface {
	CreateAccountWithPassword(ctx context.Context, in NewAccount, hash string) (Account, error)
	PasswordHash(ctx context.Context, accountID string) (string, error)
	SetPassword(ctx context.Context, accountID, hash string) error
}

type IdentityStore interface {
	CreateAccountWithIdentity(ctx context.Context, in NewAccount, identity Identity) (Account, error)
	IdentityByProviderSubject(ctx context.Context, provider, subject string) (Identity, error)
	IdentitiesByAccount(ctx context.Context, accountID string) ([]Identity, error)
	LinkIdentity(ctx context.Context, accountID string, identity Identity) (Identity, error)
	UnlinkIdentity(ctx context.Context, accountID, provider, subject string) error
}

type APIKeyStore interface {
	CreateAPIKey(ctx context.Context, key APIKey) (APIKey, error)
	APIKeyByHash(ctx context.Context, hash string) (APIKey, error)
	APIKeysByAccount(ctx context.Context, accountID string) ([]APIKey, error)
	DeleteAPIKey(ctx context.Context, accountID, keyID string) error
	TouchAPIKey(ctx context.Context, keyID string, at time.Time) error
}
```

- `auth.NewSQLiteStore(db)` creates `gothic_accounts`, `gothic_passwords`,
  `gothic_identities`, and `gothic_api_keys`. It is a reference adapter, not a
  database layer.
- `auth.NewMemoryStore()` is for tests and examples.
- Other databases implement the interfaces directly. `CreateAccountWithPassword`
  exists so the first credential is stored atomically; do not split it into two
  calls.

## Security defaults

- argon2id, 64 MiB, 3 iterations, 2 lanes.
- Password policy: 8 to 1024 bytes, no composition rules.
- Login throttle: 5 failures per 15 minutes per email plus client IP, with a
  15 minute lockout. `MemoryThrottle` is per process; implement `Throttle` for
  shared deployments.
- Session IDs regenerate on login and registration.
- Auth handlers return 500 when the CSRF middleware is missing.
- Set `session.WithSecure(true)` in production, serve over TLS, and set a stable
  `SESSION_SECRET`.
- Behind a proxy, configure `gothic.WithTrustedProxies` so `r.RemoteAddr`
  carries the client IP, or pass `auth.WithClientIP`.

## Errors

- `ErrNotFound`
- `ErrEmailTaken`
- `ErrInvalidCredentials`
- `ErrInvalidEmail`
- `ErrWeakPassword`
- `ErrNotConfigured`
- `ErrInvalidAPIKey`
- `ErrExpiredAPIKey`
- `ErrIdentityTaken`

`RateLimitError` carries `RetryAfter` and is returned by `Login` when the
throttle blocks an attempt.

## Not included yet

JWT sessions, AT Protocol, email verification, password reset, TOTP, WebAuthn,
LDAP, roles and policies, and any UI. See `examples/accounts` for a complete
app.

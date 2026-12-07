# gothic/auth/oauth

OAuth 2.0 and OpenID Connect providers for `gothic/auth`. This package runs the
authorization code flow with state, PKCE, and an OIDC nonce, then hands the
identity to `auth.LoginWithIdentity` or `auth.LinkIdentity`. Provider tokens are
discarded after the profile fetch.

```sh
go get github.com/metruzanca/gothic/auth
```

## Use

```go
oauthn := oauth.New(authn,
	oauth.WithSessions(gsession.New(sessions)),
	oauth.WithProvider(oauth.GitHub(oauth.Config{
		ClientID:     id,
		ClientSecret: secret,
		RedirectURL:  "https://app.example.com/auth/github/callback",
	})),
	oauth.WithAfterLogin("/"),
	oauth.WithAfterLink("/account"),
	oauth.WithLoginPath("/login"),
)

s.Get("/auth/github", oauthn.Begin("github"))
s.Get("/auth/github/callback", oauthn.Callback("github"))
```

`authn` must include `auth.WithIdentities(store)`, and the session middleware
must run before the OAuth routes. `Begin` and `Callback` are plain
`http.HandlerFunc`s, so the app mounts them.

## Providers

- `oauth.GitHub(oauth.Config{...})` uses `read:user` and `user:email` by default.
- `oauth.Discord(oauth.Config{...})` uses `identify` and `email`.
- `oauth.Google(ctx, oauth.Config{...})` uses OIDC discovery and returns an
  error. It defaults to `openid email profile`.
- `oauth.OIDC(ctx, oauth.OIDCConfig{...})` discovers any compliant issuer. Set
  `Name` to use the provider in routes and linking.

The OIDC constructors fetch the discovery document immediately, so start them
with a context that has a timeout. Network failures are returned from the
constructor.

## Linking

Start the flow with `?link=1` from a signed-in page:

```go
<a href="/auth/github?link=1&next=/account">Connect GitHub</a>
```

The callback adds the identity to the current account. It redirects to
`?error=identity_taken` if the identity already belongs to another account, or
`?error=oauth_session_changed` if the session changed mid-flow.

## Sign in

Without `link=1`, the callback signs in the account that owns the identity. A
new identity creates an account, and the account email is set only when the
provider reports a verified email. If the email already belongs to an account,
the callback redirects to `?error=account_exists`; it never auto-links. The app
should tell the user to sign in with their existing method and connect the
provider from the account page.

## Errors

Flow errors redirect to the configured login path with `?error=`:

- `oauth_state_missing`, `oauth_state_invalid`, `oauth_state_mismatch`,
  `oauth_state_expired`
- `oauth_access_denied`, `oauth_<provider_error>`
- `oauth_code_missing`, `oauth_exchange_failed`
- `oauth_id_token_missing`, `oauth_id_token_invalid`, `oauth_nonce_mismatch`
- `oauth_profile_failed`, `oauth_login_failed`, `oauth_link_failed`
- `account_exists`, `identity_taken`, `oauth_session_changed`

## Notes

- State and the PKCE verifier live in the gothic session under `gothic_oauth`.
  One flow runs at a time per session.
- The callback is a GET. The state value protects it, so no CSRF middleware is
  required for the callback itself.
- Register the exact `RedirectURL` with each provider.
- `next` must be a same-origin absolute path. Anything else falls back to the
  configured after-login or after-link path.
- Provider access and refresh tokens are not stored. If an app needs to call a
  provider API later, it should own that flow and token storage.

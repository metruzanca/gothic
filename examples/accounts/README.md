# Accounts example

A small account app with no client JavaScript. It shows the pieces you need
before building your own auth: accounts, argon2id password hashes, server
sessions, CSRF-protected forms, scoped API keys, and OAuth/OIDC sign in with
explicit account linking. It builds against the separate `session` and `auth`
modules.

## Run

```sh
go run ./examples/accounts
```

Open <http://localhost:8080>. The demo account is `demo@example.com` with
password `gothic-demo`. You can also create a new account from `/register`.

The example uses an in-memory SQLite database by default, so accounts and
sessions reset on every run. Set `DB_PATH=/path/to/accounts.db` to persist them.
Set `SESSION_SECRET` to a stable value, otherwise a random key is generated at
startup and old cookies stop validating after a restart.

## OAuth

OAuth buttons appear only for providers with credentials in the environment:

| Provider | Variables |
|---|---|
| GitHub | `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` |
| Discord | `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET` |
| Google | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` |

```sh
GITHUB_CLIENT_ID=... GITHUB_CLIENT_SECRET=... go run ./examples/accounts
```

Register these callback URLs with each provider:

```
http://localhost:8080/auth/github/callback
http://localhost:8080/auth/discord/callback
http://localhost:8080/auth/google/callback
```

Set `OAUTH_BASE_URL` when the app is not on `http://localhost:8080`. Google
uses OIDC discovery at startup, so it needs network access.

Sign-in behavior:

- An existing provider identity signs in its account.
- A new identity creates an account only when the provider reports a verified
  email and that email is free.
- If the email already belongs to an account, the app asks the user to sign in
  with their existing method and connect the provider from the account page. It
  never auto-links by email.
- The account page lists connected providers and offers `Connect` for the rest.
  `?link=1` starts a linking flow.
- Unlinking is refused when it would remove the last sign-in method.

## What it shows

- `gothic/session` with the SQL store, signed cookies, and `HttpOnly` plus
  `SameSite=Lax` defaults.
- `gothic.WithCSRF` with a hidden `csrf_token` field on every form. OAuth
  callbacks and API routes are exempt; OAuth uses its own state value.
- `gothic/auth` with `NewSQLiteStore`, `Register`, `Login`, `Logout`, form
  handlers, session and API key guards, identity linking, and session
  regeneration on sign in.
- `gothic/auth/oauth` with GitHub, Discord, and Google presets, PKCE, state, and
  OIDC discovery.
- scoped API keys: create one on the account page, copy it once, and send it as
  a Bearer token.
- `gothic.WriteDocument` for plain server-rendered pages without a `.gth` app.

## Routes

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/login` | Sign-in form and provider buttons |
| `POST` | `/login` | Check credentials and start a session |
| `GET` | `/register` | Registration form |
| `POST` | `/register` | Create an account and start a session |
| `POST` | `/logout` | Destroy the session |
| `GET` | `/` | Account page, requires a session |
| `POST` | `/keys` | Create an API key, requires a session |
| `POST` | `/keys/revoke` | Revoke an API key, requires a session |
| `POST` | `/identities/unlink` | Unlink a provider, requires a session |
| `GET` | `/auth/{provider}` | Start an OAuth flow |
| `GET` | `/auth/{provider}/callback` | Finish an OAuth flow |
| `GET` | `/api/account` | JSON account, requires an API key with `account:read` |

## API keys

The account page creates keys with the `account:read` scope by default. The raw
key is shown once and stored as a SHA-256 hash. Use it like this:

```sh
curl -H "Authorization: Bearer gth_..." http://localhost:8080/api/account
```

A key without `account:read` gets 403. A missing or expired key gets 401.

## Notes

CSRF protection is opt-in in core. This example enables it and exempts `/api/`.
Requests without a token get a 403. Use `gothic.WithCSRFExempt` for webhook
paths too.

Sessions are server-side. Only a signed identifier is stored in the cookie, so
rotating `SESSION_SECRET` invalidates every session. Set
`session.WithSecure(true)` in production and serve over TLS.

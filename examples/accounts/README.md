# Accounts example

A small account app with no client JavaScript. It shows the pieces you need
before building your own auth: accounts, argon2id password hashes, server
sessions, CSRF-protected forms, and scoped API keys. It builds against the
separate `session` and `auth` modules.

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

## What it shows

- `gothic/session` with the SQL store, signed cookies, and `HttpOnly` plus
  `SameSite=Lax` defaults.
- `gothic.WithCSRF` with a hidden `csrf_token` field on every form. API routes
  are exempt because Bearer clients cannot fetch a token.
- `gothic/auth` with `NewSQLiteStore`, `Register`, `Login`, `Logout`, form
  handlers, session and API key guards, and session regeneration on sign in.
- scoped API keys: create one on the account page, copy it once, and send it as
  a Bearer token.
- `gothic.WriteDocument` for plain server-rendered pages without a `.gth` app.

## Routes

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/login` | Sign-in form |
| `POST` | `/login` | Check credentials and start a session |
| `GET` | `/register` | Registration form |
| `POST` | `/register` | Create an account and start a session |
| `POST` | `/logout` | Destroy the session |
| `GET` | `/` | Account page with API keys, requires a session |
| `POST` | `/keys` | Create an API key, requires a session |
| `POST` | `/keys/revoke` | Revoke an API key, requires a session |
| `GET` | `/api/account` | JSON account, requires an API key with `account:read` |

## API keys

The account page creates keys with the `account:read` scope by default. The raw
key is shown once and stored as a SHA-256 hash. Use it like this:

```sh
curl -H "Authorization: Bearer gth_..." http://localhost:8080/api/account
```

A key without `account:read` gets 403. A missing or expired key gets 401.

## Notes

CSRF protection is opt-in in core. This example enables it and exempts
`/api/`. Requests without a token get a 403. Use `gothic.WithCSRFExempt` for
webhook paths too.

Sessions are server-side. Only a signed identifier is stored in the cookie, so
rotating `SESSION_SECRET` invalidates every session. Set
`session.WithSecure(true)` in production and serve over TLS.

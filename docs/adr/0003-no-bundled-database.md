# Auth ships store interfaces, not a database module

gothic has no database module. `auth` defines small `AccountStore`,
`PasswordStore`, and `APIKeyStore` interfaces, ships `MemoryStore` for tests,
and ships `SQLiteStore` as a reference adapter. Postgres and MySQL users
implement the interfaces until a database module exists. This keeps the
optional auth package usable without assuming a driver or dialect.

**Considered Options**: a dialect-pluggable SQL store (deferred until a
database module exists), a full multi-dialect store (rejected for v0.2 because
of maintenance and testing cost).

# Accounts, identities, and credentials are separate

An Account is a local user. An Identity links an Account to an external
Provider by `(provider, subject)`. A Credential is a secret, such as a password
or an API key. Passwords are credentials, not identities. External identities
are never auto-linked by matching email; a signed-in account must explicitly
connect them. Passwords and OAuth differ in what they can assert (email may be
missing or unverified), and auto-linking on email is an account takeover
vector.

**Considered Options**: one User row with optional provider columns (rejected:
cannot represent multiple providers cleanly), Auth.js-style auto-link on email
(rejected: unsafe).

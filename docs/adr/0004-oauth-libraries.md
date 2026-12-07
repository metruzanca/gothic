# OAuth uses x/oauth2 and go-oidc, not a multi-provider library

`auth/oauth` wraps `golang.org/x/oauth2` and `github.com/coreos/go-oidc/v3`,
with small provider presets for Google, GitHub, Discord, and generic OIDC. We
did not adopt `markbates/goth`: its user model, session store, and provider
surface would leak through the package, while gothic needs a small identity
seam and explicit control over PKCE, state, nonce, and account linking.

**Considered Options**: `markbates/goth` (rejected: ties the account model and
session handling to its abstractions), hand-written OAuth (rejected: more
protocol code to secure and maintain).

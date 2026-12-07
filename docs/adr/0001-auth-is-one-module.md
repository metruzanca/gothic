# Auth is one optional module with phased methods

`gothic/auth` started with passwords and server sessions, and the roadmap adds
OAuth, JWT, and AT Protocol. We keep one `auth` module with subpackages
(`auth/oauth`, `auth/jwt`, `auth/atproto`) released in phases, instead of
separate top-level modules. One module keeps a single Account, Identity, and
Credential model, one import path, and one release tag per phase. The cost is a
larger module graph; Go only builds imported packages, so apps that do not use
OAuth do not compile its dependencies.

**Considered Options**: separate top-level modules per method (rejected:
fragmented model and multiple release tags), one module with every method in
the root package (rejected: the root would depend on every provider library).

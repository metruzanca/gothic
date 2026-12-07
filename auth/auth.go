// Package auth provides optional authentication for gothic applications.
//
// An Account is a local user. Passwords and API keys are Credentials that
// authenticate an account. External providers link to an account through an
// Identity in later releases.
//
// The package owns no database. AccountStore, PasswordStore, and APIKeyStore
// are small interfaces. SQLiteStore is a reference adapter and MemoryStore is
// for tests and examples.
package auth

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// DefaultSessionKey is the session value that holds the account ID.
const DefaultSessionKey = "gothic_account"

// Errors returned by this package.
var (
	ErrNotFound           = errors.New("auth: not found")
	ErrEmailTaken         = errors.New("auth: email already registered")
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrInvalidEmail       = errors.New("auth: invalid email")
	ErrWeakPassword       = errors.New("auth: weak password")
	ErrNotConfigured      = errors.New("auth: not configured")
	ErrInvalidAPIKey      = errors.New("auth: invalid api key")
	ErrExpiredAPIKey      = errors.New("auth: expired api key")
	ErrIdentityTaken      = errors.New("auth: identity already linked")
)

// Method reports how a request was authenticated.
type Method string

const (
	// MethodSession means the request carried a signed session cookie.
	MethodSession Method = "session"
	// MethodAPIKey means the request carried a bearer API key.
	MethodAPIKey Method = "api_key"
)

// Principal is the authenticated account for one request.
type Principal struct {
	Account  Account
	Scopes   []string
	APIKeyID string
	Method   Method
}

// RateLimitError reports a login attempt that the throttle rejected.
type RateLimitError struct {
	RetryAfter time.Duration
}

// Error implements error.
func (e *RateLimitError) Error() string {
	return fmt.Sprintf("auth: too many attempts, retry in %s", e.RetryAfter.Round(time.Second))
}

// Auth connects credentials, guards, and handlers to an account store.
type Auth struct {
	accounts   AccountStore
	passwords  PasswordStore
	identities IdentityStore
	apiKeys    APIKeyStore
	sessions   SessionSource
	throttle   Throttle
	policy     PasswordPolicy

	sessionKey      string
	loginPath       string
	registerPath    string
	afterLoginPath  string
	afterLogoutPath string
	clientIP        func(*http.Request) string

	touchMu   sync.Mutex
	lastTouch map[string]time.Time
}

// Option configures an Auth.
type Option func(*Auth)

// WithAccounts sets the account store. It is required for login, sessions,
// and API key authentication.
func WithAccounts(store AccountStore) Option {
	return func(a *Auth) { a.accounts = store }
}

// WithPasswords sets the password store. It is required for registration and
// password login.
func WithPasswords(store PasswordStore) Option {
	return func(a *Auth) { a.passwords = store }
}

// WithAPIKeys sets the API key store. It is required for API key support.
func WithAPIKeys(store APIKeyStore) Option {
	return func(a *Auth) { a.apiKeys = store }
}

// WithIdentities sets the identity store. It is required for external
// providers and account linking.
func WithIdentities(store IdentityStore) Option {
	return func(a *Auth) { a.identities = store }
}

// WithSessions sets the session source. It is required for session login.
func WithSessions(source SessionSource) Option {
	return func(a *Auth) { a.sessions = source }
}

// WithThrottle sets the login throttle. A nil throttle is ignored.
func WithThrottle(throttle Throttle) Option {
	return func(a *Auth) {
		if throttle != nil {
			a.throttle = throttle
		}
	}
}

// WithPasswordPolicy sets the password policy.
func WithPasswordPolicy(policy PasswordPolicy) Option {
	return func(a *Auth) { a.policy = policy }
}

// WithClientIP overrides how the client IP is read for throttling. The
// default uses the host in r.RemoteAddr, which core gothic rewrites when
// trusted proxies are configured.
func WithClientIP(fn func(*http.Request) string) Option {
	return func(a *Auth) { a.clientIP = fn }
}

// WithSessionKey sets the session value that holds the account ID.
func WithSessionKey(key string) Option {
	return func(a *Auth) {
		if key != "" {
			a.sessionKey = key
		}
	}
}

// WithLoginPath sets the path handlers redirect to after a failed login.
func WithLoginPath(path string) Option {
	return func(a *Auth) {
		if path != "" {
			a.loginPath = path
		}
	}
}

// WithRegisterPath sets the path handlers redirect to after a failed
// registration.
func WithRegisterPath(path string) Option {
	return func(a *Auth) {
		if path != "" {
			a.registerPath = path
		}
	}
}

// WithAfterLoginPath sets the default redirect after a successful login or
// registration when no next path is supplied.
func WithAfterLoginPath(path string) Option {
	return func(a *Auth) {
		if path != "" {
			a.afterLoginPath = path
		}
	}
}

// WithAfterLogoutPath sets the redirect after logout.
func WithAfterLogoutPath(path string) Option {
	return func(a *Auth) {
		if path != "" {
			a.afterLogoutPath = path
		}
	}
}

// New returns an Auth with memory throttling and safe defaults.
func New(opts ...Option) *Auth {
	a := &Auth{
		throttle:        NewMemoryThrottle(),
		policy:          DefaultPasswordPolicy(),
		sessionKey:      DefaultSessionKey,
		loginPath:       "/login",
		registerPath:    "/register",
		afterLoginPath:  "/",
		afterLogoutPath: "/",
		lastTouch:       map[string]time.Time{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(a)
		}
	}
	return a
}

// CurrentPrincipal returns the principal set by LoadSession or RequireAPIKey.
func (a *Auth) CurrentPrincipal(r *http.Request) (Principal, bool) {
	principal, ok := r.Context().Value(principalKey{}).(Principal)
	return principal, ok
}

// CurrentAccount returns the authenticated account.
func (a *Auth) CurrentAccount(r *http.Request) (Account, bool) {
	principal, ok := a.CurrentPrincipal(r)
	if !ok {
		return Account{}, false
	}
	return principal.Account, true
}

func (a *Auth) key() string {
	if a.sessionKey != "" {
		return a.sessionKey
	}
	return DefaultSessionKey
}

func (a *Auth) clientIPFor(r *http.Request) string {
	if a.clientIP != nil {
		return a.clientIP(r)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Package oauth adapts OAuth 2.0 and OpenID Connect providers to gothic/auth.
//
// The package owns the browser flow: state, PKCE, optional OIDC nonce and
// discovery, code exchange, profile fetch, and explicit account linking. It
// discards provider tokens after the profile fetch. Applications mount the
// Begin and Callback handlers on their own routes.
package oauth

import (
	"sort"

	"github.com/metruzanca/gothic/auth"
)

// Manager runs the OAuth flow for a set of named providers.
type Manager struct {
	auth       *auth.Auth
	sessions   auth.SessionSource
	providers  map[string]*Provider
	afterLogin string
	afterLink  string
	loginPath  string
}

// Option configures a Manager.
type Option func(*Manager)

// WithSessions sets the session source used for transient state.
func WithSessions(source auth.SessionSource) Option {
	return func(m *Manager) { m.sessions = source }
}

// WithProvider adds one provider. A later provider with the same name replaces
// an earlier one.
func WithProvider(provider *Provider) Option {
	return func(m *Manager) {
		if provider != nil && provider.Name != "" {
			m.providers[provider.Name] = provider
		}
	}
}

// WithProviders adds several providers.
func WithProviders(providers ...*Provider) Option {
	return func(m *Manager) {
		for _, provider := range providers {
			WithProvider(provider)(m)
		}
	}
}

// WithAfterLogin sets the fallback redirect after a successful sign in.
func WithAfterLogin(path string) Option {
	return func(m *Manager) {
		if path != "" {
			m.afterLogin = path
		}
	}
}

// WithAfterLink sets the fallback redirect after linking an identity.
func WithAfterLink(path string) Option {
	return func(m *Manager) {
		if path != "" {
			m.afterLink = path
		}
	}
}

// WithLoginPath sets where flow errors redirect.
func WithLoginPath(path string) Option {
	return func(m *Manager) {
		if path != "" {
			m.loginPath = path
		}
	}
}

// New returns a Manager for authn. Add providers with WithProvider.
func New(authn *auth.Auth, opts ...Option) *Manager {
	if authn == nil {
		panic("auth/oauth: nil auth")
	}
	m := &Manager{
		auth:       authn,
		providers:  map[string]*Provider{},
		afterLogin: "/",
		afterLink:  "/",
		loginPath:  "/login",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// Providers returns the configured provider names in sorted order.
func (m *Manager) Providers() []string {
	names := make([]string, 0, len(m.providers))
	for name := range m.providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

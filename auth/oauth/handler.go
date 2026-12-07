package oauth

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/auth"
)

// Begin starts the authorization code flow. It preserves a same-origin next
// query parameter. Add link=1 to link the provider to the signed-in account.
func (m *Manager) Begin(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider, ok := m.providers[name]
		if !ok {
			gothic.WriteError(w, r, gothic.NotFound("unknown oauth provider"))
			return
		}
		if m.sessions == nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: session source is not configured", nil))
			return
		}
		sess := m.sessions.Session(r)
		if sess == nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: session middleware is required", nil))
			return
		}
		record, err := newStateRecord(provider.Name)
		if err != nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: cannot create state", err))
			return
		}
		record.Next = safeNext(r.URL.Query().Get("next"))
		if r.URL.Query().Get("link") == "1" {
			account, ok := m.auth.CurrentAccount(r)
			if !ok {
				http.Redirect(w, r, m.loginRedirect(r), http.StatusSeeOther)
				return
			}
			record.Link = true
			record.AccountID = account.ID
		}
		if provider.Verifier != nil {
			nonce, err := randomToken()
			if err != nil {
				gothic.WriteError(w, r, gothic.Internal("auth/oauth: cannot create nonce", err))
				return
			}
			record.Nonce = nonce
		}
		raw, err := encodeState(record)
		if err != nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: cannot encode state", err))
			return
		}
		sess.Set(stateKey, raw)

		options := []oauth2.AuthCodeOption{
			oauth2.SetAuthURLParam("code_challenge", pkceChallenge(record.Verifier)),
			oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		}
		if record.Nonce != "" {
			options = append(options, oidc.Nonce(record.Nonce))
		}
		http.Redirect(w, r, provider.OAuth2.AuthCodeURL(record.State, options...), http.StatusSeeOther)
	}
}

// Callback completes the flow, signs the account in, or links the identity.
func (m *Manager) Callback(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider, ok := m.providers[name]
		if !ok {
			gothic.WriteError(w, r, gothic.NotFound("unknown oauth provider"))
			return
		}
		if m.sessions == nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: session source is not configured", nil))
			return
		}
		sess := m.sessions.Session(r)
		if sess == nil {
			gothic.WriteError(w, r, gothic.Internal("auth/oauth: session middleware is required", nil))
			return
		}
		raw := sess.GetString(stateKey)
		sess.Delete(stateKey)
		if raw == "" {
			m.fail(w, r, "oauth_state_missing")
			return
		}
		record, err := decodeState(raw)
		if err != nil || record.Provider != provider.Name {
			m.fail(w, r, "oauth_state_invalid")
			return
		}
		if time.Since(record.CreatedAt) > stateTTL {
			m.fail(w, r, "oauth_state_expired")
			return
		}
		if !equalState(record.State, r.URL.Query().Get("state")) {
			m.fail(w, r, "oauth_state_mismatch")
			return
		}
		if providerError := r.URL.Query().Get("error"); providerError != "" {
			m.fail(w, r, "oauth_"+providerError)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			m.fail(w, r, "oauth_code_missing")
			return
		}
		token, err := provider.exchange(r.Context(), code, oauth2.SetAuthURLParam("code_verifier", record.Verifier))
		if err != nil {
			m.fail(w, r, "oauth_exchange_failed")
			return
		}
		var idToken *oidc.IDToken
		if provider.Verifier != nil {
			rawID, ok := token.Extra("id_token").(string)
			if !ok {
				m.fail(w, r, "oauth_id_token_missing")
				return
			}
			idToken, err = provider.Verifier.Verify(r.Context(), rawID)
			if err != nil {
				m.fail(w, r, "oauth_id_token_invalid")
				return
			}
			if record.Nonce != "" && idToken.Nonce != record.Nonce {
				m.fail(w, r, "oauth_nonce_mismatch")
				return
			}
		}
		identity, err := provider.Fetch(r.Context(), provider.client(), token, idToken)
		if err != nil {
			m.fail(w, r, "oauth_profile_failed")
			return
		}
		identity.Provider = provider.Name

		if record.Link {
			account, ok := m.auth.CurrentAccount(r)
			if !ok || account.ID != record.AccountID {
				m.fail(w, r, "oauth_session_changed")
				return
			}
			if _, err := m.auth.LinkIdentity(r.Context(), account.ID, identity); err != nil {
				if errors.Is(err, auth.ErrIdentityTaken) {
					m.fail(w, r, "identity_taken")
				} else {
					m.fail(w, r, "oauth_link_failed")
				}
				return
			}
			m.redirect(w, r, record.Next, m.afterLink)
			return
		}
		if _, err := m.auth.LoginWithIdentity(r, identity); err != nil {
			if errors.Is(err, auth.ErrEmailTaken) {
				m.fail(w, r, "account_exists")
			} else {
				m.fail(w, r, "oauth_login_failed")
			}
			return
		}
		m.redirect(w, r, record.Next, m.afterLogin)
	}
}

func (m *Manager) loginRedirect(r *http.Request) string {
	target := m.loginPath
	if target == "" {
		target = "/login"
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return target + "?next=" + url.QueryEscape(r.URL.RequestURI())
	}
	query := parsed.Query()
	query.Set("next", r.URL.RequestURI())
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func (m *Manager) fail(w http.ResponseWriter, r *http.Request, code string) {
	target := m.loginPath
	if target == "" {
		target = "/login"
	}
	parsed, err := url.Parse(target)
	if err != nil {
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	query := parsed.Query()
	query.Set("error", code)
	parsed.RawQuery = query.Encode()
	http.Redirect(w, r, parsed.String(), http.StatusSeeOther)
}

func (m *Manager) redirect(w http.ResponseWriter, r *http.Request, next, fallback string) {
	target := safeNext(next)
	if target == "" {
		target = fallback
	}
	if target == "" {
		target = "/"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

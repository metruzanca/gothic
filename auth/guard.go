package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/metruzanca/gothic"
)

// Session is the narrow session surface auth needs. gothic/session,
// alexedwards/scs, and a JWT strategy can all satisfy it.
type Session interface {
	GetString(key string) string
	Set(key string, value any)
	Delete(key string)
	Regenerate()
	Destroy()
}

// SessionSource returns the session for a request, or nil when the session
// middleware is not installed.
type SessionSource interface {
	Session(r *http.Request) Session
}

type principalKey struct{}

// StartSession regenerates the session and stores the account ID.
func (a *Auth) StartSession(r *http.Request, accountID string) error {
	if a.sessions == nil {
		return fmt.Errorf("%w: sessions", ErrNotConfigured)
	}
	if strings.TrimSpace(accountID) == "" {
		return errors.New("auth: account id is empty")
	}
	sess := a.sessions.Session(r)
	if sess == nil {
		return fmt.Errorf("auth: session middleware is not installed: %w", ErrNotConfigured)
	}
	sess.Regenerate()
	sess.Set(a.key(), accountID)
	return nil
}

// Logout destroys the current session.
func (a *Auth) Logout(r *http.Request) error {
	if a.sessions == nil {
		return fmt.Errorf("%w: sessions", ErrNotConfigured)
	}
	sess := a.sessions.Session(r)
	if sess == nil {
		return fmt.Errorf("auth: session middleware is not installed: %w", ErrNotConfigured)
	}
	sess.Destroy()
	return nil
}

// LoadSession loads the account from the session into the request context.
// It never rejects the request.
func (a *Auth) LoadSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if principal, ok := a.sessionPrincipal(r); ok {
			r = r.WithContext(context.WithValue(r.Context(), principalKey{}, principal))
		}
		next.ServeHTTP(w, r)
	})
}

// RequireSession rejects anonymous and API key requests with 401.
func (a *Auth) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := a.CurrentPrincipal(r)
		if !ok || principal.Method != MethodSession {
			gothic.WriteError(w, r, gothic.Unauthorized("sign in required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireSessionRedirect sends anonymous browser requests to loginPath with a
// next query parameter.
func (a *Auth) RequireSessionRedirect(loginPath string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := a.CurrentPrincipal(r)
			if !ok || principal.Method != MethodSession {
				target := loginPath
				if target == "" {
					target = a.loginPath
				}
				if r.Method == http.MethodGet {
					target += "?next=" + url.QueryEscape(r.URL.RequestURI())
				}
				http.Redirect(w, r, target, http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAPIKey rejects requests without a valid bearer API key.
func (a *Auth) RequireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := a.AuthenticateAPIKey(r)
		if err != nil {
			switch {
			case errors.Is(err, ErrNotConfigured):
				gothic.WriteError(w, r, gothic.Internal("auth: api key authentication is not configured", err))
			case errors.Is(err, ErrInvalidAPIKey), errors.Is(err, ErrExpiredAPIKey):
				w.Header().Set("WWW-Authenticate", `Bearer realm="gothic"`)
				gothic.WriteError(w, r, gothic.Unauthorized("invalid or missing api key"))
			default:
				gothic.WriteError(w, r, gothic.Internal("internal server error", err))
			}
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), principalKey{}, principal))
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) sessionPrincipal(r *http.Request) (Principal, bool) {
	if a.accounts == nil || a.sessions == nil {
		return Principal{}, false
	}
	sess := a.sessions.Session(r)
	if sess == nil {
		return Principal{}, false
	}
	id := strings.TrimSpace(sess.GetString(a.key()))
	if id == "" {
		return Principal{}, false
	}
	account, err := a.accounts.AccountByID(r.Context(), id)
	if err != nil {
		return Principal{}, false
	}
	return Principal{Account: account, Method: MethodSession}, true
}

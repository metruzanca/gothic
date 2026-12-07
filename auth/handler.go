package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/metruzanca/gothic"
)

// Register creates an account with a password. It does not start a session;
// call StartSession or use RegisterHandler.
func (a *Auth) Register(ctx context.Context, email, name, password string) (Account, error) {
	if a.passwords == nil {
		return Account{}, ErrNotConfigured
	}
	email = NormalizeEmail(email)
	if err := validateEmail(email); err != nil {
		return Account{}, err
	}
	if a.accounts != nil {
		if _, err := a.accounts.AccountByEmail(ctx, email); err == nil {
			return Account{}, ErrEmailTaken
		} else if !errors.Is(err, ErrNotFound) {
			return Account{}, err
		}
	}
	if err := a.policy.validate(password); err != nil {
		return Account{}, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return Account{}, err
	}
	return a.passwords.CreateAccountWithPassword(ctx, NewAccount{Email: email, Name: strings.TrimSpace(name)}, hash)
}

// Login checks credentials, applies the throttle, and starts a session.
func (a *Auth) Login(r *http.Request, email, password string) (Account, error) {
	if a.accounts == nil || a.passwords == nil {
		return Account{}, ErrNotConfigured
	}
	email = NormalizeEmail(email)
	throttleKey := "login|" + a.clientIPFor(r) + "|" + email
	if a.throttle != nil {
		if allowed, retryAfter := a.throttle.Allowed(r.Context(), throttleKey); !allowed {
			return Account{}, &RateLimitError{RetryAfter: retryAfter}
		}
	}
	account, hash, err := a.lookupPassword(r, email)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return Account{}, err
		}
		CheckPassword(dummyHash(), password)
		if a.throttle != nil {
			a.throttle.RecordFailure(r.Context(), throttleKey)
		}
		return Account{}, ErrInvalidCredentials
	}
	if !CheckPassword(hash, password) {
		if a.throttle != nil {
			a.throttle.RecordFailure(r.Context(), throttleKey)
		}
		return Account{}, ErrInvalidCredentials
	}
	if a.throttle != nil {
		a.throttle.Reset(r.Context(), throttleKey)
	}
	if err := a.StartSession(r, account.ID); err != nil {
		return Account{}, err
	}
	return account, nil
}

func (a *Auth) lookupPassword(r *http.Request, email string) (Account, string, error) {
	if email == "" {
		return Account{}, "", ErrNotFound
	}
	account, err := a.accounts.AccountByEmail(r.Context(), email)
	if err != nil {
		return Account{}, "", err
	}
	hash, err := a.passwords.PasswordHash(r.Context(), account.ID)
	if err != nil {
		return Account{}, "", err
	}
	return account, hash, nil
}

// RegisterHandler parses a form, creates the account, and starts a session.
// It requires the gothic CSRF middleware.
func (a *Auth) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if !a.requireCSRF(w, r) {
		return
	}
	if err := r.ParseForm(); err != nil {
		a.redirectError(w, r, a.registerPath, "invalid_form")
		return
	}
	account, err := a.Register(r.Context(), r.PostForm.Get("email"), r.PostForm.Get("name"), r.PostForm.Get("password"))
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailTaken):
			a.redirectError(w, r, a.registerPath, "email_taken")
		case errors.Is(err, ErrWeakPassword):
			a.redirectError(w, r, a.registerPath, "weak_password")
		case errors.Is(err, ErrInvalidEmail):
			a.redirectError(w, r, a.registerPath, "invalid_email")
		case errors.Is(err, ErrNotConfigured):
			gothic.WriteError(w, r, gothic.Internal("auth: registration is not configured", err))
		default:
			gothic.WriteError(w, r, gothic.Internal("internal server error", err))
		}
		return
	}
	if err := a.StartSession(r, account.ID); err != nil {
		gothic.WriteError(w, r, gothic.Internal("auth: cannot start a session", err))
		return
	}
	target := safeNext(r.PostForm.Get("next"))
	if target == "" {
		target = a.afterLoginPath
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// LoginHandler parses a form, checks credentials, and starts a session. It
// requires the gothic CSRF middleware.
func (a *Auth) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if !a.requireCSRF(w, r) {
		return
	}
	if err := r.ParseForm(); err != nil {
		a.redirectError(w, r, a.loginPath, "invalid_form")
		return
	}
	_, err := a.Login(r, r.PostForm.Get("email"), r.PostForm.Get("password"))
	if err != nil {
		var limited *RateLimitError
		switch {
		case errors.As(err, &limited):
			seconds := int(limited.RetryAfter / time.Second)
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			gothic.WriteError(w, r, gothic.Errorf(http.StatusTooManyRequests, "rate_limited", "too many sign-in attempts, retry in %d seconds", seconds))
		case errors.Is(err, ErrInvalidCredentials):
			a.redirectError(w, r, a.loginPath, "invalid_credentials")
		case errors.Is(err, ErrNotConfigured):
			gothic.WriteError(w, r, gothic.Internal("auth: login is not configured", err))
		default:
			gothic.WriteError(w, r, gothic.Internal("internal server error", err))
		}
		return
	}
	target := safeNext(r.PostForm.Get("next"))
	if target == "" {
		target = a.afterLoginPath
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// LogoutHandler destroys the session and redirects. It requires the gothic
// CSRF middleware.
func (a *Auth) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if !a.requireCSRF(w, r) {
		return
	}
	if err := a.Logout(r); err != nil {
		gothic.WriteError(w, r, gothic.Internal("auth: cannot end the session", err))
		return
	}
	http.Redirect(w, r, a.afterLogoutPath, http.StatusSeeOther)
}

func (a *Auth) requireCSRF(w http.ResponseWriter, r *http.Request) bool {
	if gothic.CSRFToken(r) == "" {
		gothic.WriteError(w, r, gothic.Internal("auth: CSRF middleware is required", nil))
		return false
	}
	return true
}

func (a *Auth) redirectError(w http.ResponseWriter, r *http.Request, path, code string) {
	if path == "" {
		path = "/"
	}
	target, err := url.Parse(path)
	if err != nil {
		http.Redirect(w, r, path, http.StatusSeeOther)
		return
	}
	query := target.Query()
	query.Set("error", code)
	target.RawQuery = query.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

// safeNext only allows same-origin absolute paths.
func safeNext(next string) string {
	if next == "" || strings.Contains(next, "\\") || strings.ContainsAny(next, "\r\n") {
		return ""
	}
	target, err := url.Parse(next)
	if err != nil || target.IsAbs() || target.Host != "" || !strings.HasPrefix(target.Path, "/") {
		return ""
	}
	return target.RequestURI()
}

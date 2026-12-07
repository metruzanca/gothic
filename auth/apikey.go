package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/metruzanca/gothic"
)

// APIKey is a scoped credential for programmatic access. Hash is the SHA-256
// of the secret and must never be rendered.
type APIKey struct {
	ID         string
	AccountID  string
	Name       string
	Prefix     string
	Hash       string
	Scopes     []string
	ExpiresAt  time.Time
	LastUsedAt time.Time
	CreatedAt  time.Time
}

// APIKeyStore stores API key credentials.
type APIKeyStore interface {
	CreateAPIKey(ctx context.Context, key APIKey) (APIKey, error)
	APIKeyByHash(ctx context.Context, hash string) (APIKey, error)
	APIKeysByAccount(ctx context.Context, accountID string) ([]APIKey, error)
	DeleteAPIKey(ctx context.Context, accountID, keyID string) error
	TouchAPIKey(ctx context.Context, keyID string, at time.Time) error
}

// CreateAPIKey generates a key, stores its hash, and returns the raw key once.
// A zero expiresAt means the key never expires.
func (a *Auth) CreateAPIKey(ctx context.Context, accountID, name string, scopes []string, expiresAt time.Time) (string, APIKey, error) {
	if a.apiKeys == nil {
		return "", APIKey{}, ErrNotConfigured
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", APIKey{}, errors.New("auth: api key name is required")
	}
	if accountID == "" {
		return "", APIKey{}, errors.New("auth: account id is empty")
	}
	if a.accounts != nil {
		if _, err := a.accounts.AccountByID(ctx, accountID); err != nil {
			return "", APIKey{}, err
		}
	}
	secret := randomToken(32)
	raw := "gth_" + secret
	sum := sha256.Sum256([]byte(raw))
	now := time.Now()
	key := APIKey{
		ID:        newID(),
		AccountID: accountID,
		Name:      name,
		Prefix:    raw[:12],
		Hash:      hex.EncodeToString(sum[:]),
		Scopes:    normalizeScopes(scopes),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
	created, err := a.apiKeys.CreateAPIKey(ctx, key)
	if err != nil {
		return "", APIKey{}, err
	}
	created.Hash = ""
	return raw, created, nil
}

// APIKeys lists the account's keys without their hashes.
func (a *Auth) APIKeys(ctx context.Context, accountID string) ([]APIKey, error) {
	if a.apiKeys == nil {
		return nil, ErrNotConfigured
	}
	keys, err := a.apiKeys.APIKeysByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	for i := range keys {
		keys[i].Hash = ""
	}
	return keys, nil
}

// RevokeAPIKey removes a key that belongs to accountID.
func (a *Auth) RevokeAPIKey(ctx context.Context, accountID, keyID string) error {
	if a.apiKeys == nil {
		return ErrNotConfigured
	}
	return a.apiKeys.DeleteAPIKey(ctx, accountID, keyID)
}

// AuthenticateAPIKey reads a bearer key and returns its principal.
func (a *Auth) AuthenticateAPIKey(r *http.Request) (Principal, error) {
	if a.apiKeys == nil || a.accounts == nil {
		return Principal{}, ErrNotConfigured
	}
	raw, ok := bearerToken(r)
	if !ok || !strings.HasPrefix(raw, "gth_") {
		return Principal{}, ErrInvalidAPIKey
	}
	sum := sha256.Sum256([]byte(raw))
	key, err := a.apiKeys.APIKeyByHash(r.Context(), hex.EncodeToString(sum[:]))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Principal{}, ErrInvalidAPIKey
		}
		return Principal{}, err
	}
	if !key.ExpiresAt.IsZero() && time.Now().After(key.ExpiresAt) {
		return Principal{}, ErrExpiredAPIKey
	}
	account, err := a.accounts.AccountByID(r.Context(), key.AccountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Principal{}, ErrInvalidAPIKey
		}
		return Principal{}, err
	}
	a.touch(r.Context(), key.ID)
	return Principal{
		Account:  account,
		Scopes:   key.Scopes,
		APIKeyID: key.ID,
		Method:   MethodAPIKey,
	}, nil
}

// RequireScope rejects requests whose API key does not carry scope. The
// wildcard "*" grants every scope.
func (a *Auth) RequireScope(scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := a.CurrentPrincipal(r)
			if !ok || principal.Method != MethodAPIKey {
				gothic.WriteError(w, r, gothic.Forbidden("api key required"))
				return
			}
			if !hasScope(principal.Scopes, scope) {
				gothic.WriteError(w, r, gothic.Forbidden("missing scope: "+scope))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *Auth) touch(ctx context.Context, keyID string) {
	now := time.Now()
	a.touchMu.Lock()
	last, seen := a.lastTouch[keyID]
	if seen && now.Sub(last) < time.Minute {
		a.touchMu.Unlock()
		return
	}
	a.lastTouch[keyID] = now
	if len(a.lastTouch) > 4096 {
		for id, at := range a.lastTouch {
			if now.Sub(at) > time.Hour {
				delete(a.lastTouch, id)
			}
		}
	}
	a.touchMu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_ = a.apiKeys.TouchAPIKey(ctx, keyID, now)
}

func bearerToken(r *http.Request) (string, bool) {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return "", false
	}
	return fields[1], true
}

func hasScope(scopes []string, scope string) bool {
	for _, candidate := range scopes {
		if candidate == "*" || candidate == scope {
			return true
		}
	}
	return false
}

func normalizeScopes(scopes []string) []string {
	seen := make(map[string]bool, len(scopes))
	out := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope == "" || seen[scope] {
			continue
		}
		seen[scope] = true
		out = append(out, scope)
	}
	return out
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("auth: read token: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

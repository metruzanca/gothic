package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Identity links an Account to an external Provider. Subject is the
// provider's stable user identifier.
type Identity struct {
	Provider      string
	Subject       string
	AccountID     string
	Email         string
	EmailVerified bool
	Name          string
	AvatarURL     string
	CreatedAt     time.Time
}

// IdentityStore stores external identities. CreateAccountWithIdentity creates
// the account and its first identity in one operation so a crash cannot leave
// an account without a login method.
type IdentityStore interface {
	CreateAccountWithIdentity(ctx context.Context, in NewAccount, identity Identity) (Account, error)
	IdentityByProviderSubject(ctx context.Context, provider, subject string) (Identity, error)
	IdentitiesByAccount(ctx context.Context, accountID string) ([]Identity, error)
	LinkIdentity(ctx context.Context, accountID string, identity Identity) (Identity, error)
	UnlinkIdentity(ctx context.Context, accountID, provider, subject string) error
}

// LoginWithIdentity signs in an existing identity or creates a new account for
// it. It never links to an existing account by email; an email conflict is
// returned as ErrEmailTaken so the app can ask the user to sign in and link.
func (a *Auth) LoginWithIdentity(r *http.Request, identity Identity) (Account, error) {
	if a.identities == nil || a.accounts == nil || a.sessions == nil {
		return Account{}, ErrNotConfigured
	}
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Account{}, err
	}
	existing, err := a.identities.IdentityByProviderSubject(r.Context(), identity.Provider, identity.Subject)
	if err == nil {
		account, err := a.accounts.AccountByID(r.Context(), existing.AccountID)
		if err != nil {
			return Account{}, err
		}
		if err := a.StartSession(r, account.ID); err != nil {
			return Account{}, err
		}
		return account, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Account{}, err
	}
	email := ""
	if identity.EmailVerified {
		email = identity.Email
	}
	account, err := a.identities.CreateAccountWithIdentity(r.Context(), NewAccount{Email: email, Name: identity.Name}, identity)
	if err != nil {
		return Account{}, err
	}
	if err := a.StartSession(r, account.ID); err != nil {
		return Account{}, err
	}
	return account, nil
}

// LinkIdentity attaches an identity to an account. The store rejects an
// identity that is already linked elsewhere with ErrIdentityTaken.
func (a *Auth) LinkIdentity(ctx context.Context, accountID string, identity Identity) (Identity, error) {
	if a.identities == nil {
		return Identity{}, ErrNotConfigured
	}
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Identity{}, err
	}
	return a.identities.LinkIdentity(ctx, accountID, identity)
}

// Identities lists the account's linked providers.
func (a *Auth) Identities(ctx context.Context, accountID string) ([]Identity, error) {
	if a.identities == nil {
		return nil, ErrNotConfigured
	}
	return a.identities.IdentitiesByAccount(ctx, accountID)
}

// UnlinkIdentity removes one linked provider from an account.
func (a *Auth) UnlinkIdentity(ctx context.Context, accountID, provider, subject string) error {
	if a.identities == nil {
		return ErrNotConfigured
	}
	return a.identities.UnlinkIdentity(ctx, accountID, strings.TrimSpace(provider), strings.TrimSpace(subject))
}

func normalizeIdentity(identity Identity) (Identity, error) {
	identity.Provider = strings.TrimSpace(identity.Provider)
	identity.Subject = strings.TrimSpace(identity.Subject)
	identity.Email = NormalizeEmail(identity.Email)
	identity.Name = strings.TrimSpace(identity.Name)
	if identity.Provider == "" || identity.Subject == "" {
		return Identity{}, errors.New("auth: identity provider and subject are required")
	}
	return identity, nil
}

func identityKey(provider, subject string) string {
	return provider + "\x00" + subject
}

package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// Account is a local user.
type Account struct {
	ID        string
	Email     string // normalized, empty when the account has no email
	Name      string
	CreatedAt time.Time
}

// NewAccount is the input for account creation.
type NewAccount struct {
	Email string
	Name  string
}

// AccountStore reads accounts. Accounts are created through the credential
// store so the first credential is stored atomically.
type AccountStore interface {
	AccountByID(ctx context.Context, id string) (Account, error)
	AccountByEmail(ctx context.Context, email string) (Account, error)
}

// NormalizeEmail trims whitespace and lowercases an address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validateEmail rejects addresses that are empty, too long, or malformed.
func validateEmail(email string) error {
	if email == "" || len(email) > 254 {
		return ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return ErrInvalidEmail
	}
	return nil
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("auth: read id: %v", err))
	}
	return hex.EncodeToString(b)
}

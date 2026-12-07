package auth

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryStore keeps accounts, passwords, and API keys in process memory. It is
// for tests and small examples, not production.
type MemoryStore struct {
	mu           sync.RWMutex
	accounts     map[string]Account
	byEmail      map[string]string
	passwords    map[string]string
	identities   map[string]Identity
	apiKeys      map[string]APIKey
	apiKeyByHash map[string]string
}

// NewMemoryStore returns an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		accounts:     map[string]Account{},
		byEmail:      map[string]string{},
		passwords:    map[string]string{},
		identities:   map[string]Identity{},
		apiKeys:      map[string]APIKey{},
		apiKeyByHash: map[string]string{},
	}
}

// AccountByID implements AccountStore.
func (s *MemoryStore) AccountByID(ctx context.Context, id string) (Account, error) {
	if err := ctx.Err(); err != nil {
		return Account{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	account, ok := s.accounts[id]
	if !ok {
		return Account{}, ErrNotFound
	}
	return account, nil
}

// AccountByEmail implements AccountStore.
func (s *MemoryStore) AccountByEmail(ctx context.Context, email string) (Account, error) {
	if err := ctx.Err(); err != nil {
		return Account{}, err
	}
	email = NormalizeEmail(email)
	if email == "" {
		return Account{}, ErrNotFound
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byEmail[email]
	if !ok {
		return Account{}, ErrNotFound
	}
	account, ok := s.accounts[id]
	if !ok {
		return Account{}, ErrNotFound
	}
	return account, nil
}

// CreateAccountWithPassword implements PasswordStore.
func (s *MemoryStore) CreateAccountWithPassword(ctx context.Context, in NewAccount, hash string) (Account, error) {
	if err := ctx.Err(); err != nil {
		return Account{}, err
	}
	email := NormalizeEmail(in.Email)
	if email == "" {
		return Account{}, ErrInvalidEmail
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	account, err := s.createAccountLocked(NewAccount{Email: email, Name: in.Name})
	if err != nil {
		return Account{}, err
	}
	s.passwords[account.ID] = hash
	return account, nil
}

func (s *MemoryStore) createAccountLocked(in NewAccount) (Account, error) {
	email := NormalizeEmail(in.Email)
	if email != "" {
		if _, ok := s.byEmail[email]; ok {
			return Account{}, ErrEmailTaken
		}
	}
	account := Account{
		ID:        newID(),
		Email:     email,
		Name:      strings.TrimSpace(in.Name),
		CreatedAt: time.Now(),
	}
	s.accounts[account.ID] = account
	if email != "" {
		s.byEmail[email] = account.ID
	}
	return account, nil
}

// PasswordHash implements PasswordStore.
func (s *MemoryStore) PasswordHash(ctx context.Context, accountID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	hash, ok := s.passwords[accountID]
	if !ok {
		return "", ErrNotFound
	}
	return hash, nil
}

// SetPassword implements PasswordStore.
func (s *MemoryStore) SetPassword(ctx context.Context, accountID, hash string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[accountID]; !ok {
		return ErrNotFound
	}
	s.passwords[accountID] = hash
	return nil
}

// CreateAccountWithIdentity implements IdentityStore.
func (s *MemoryStore) CreateAccountWithIdentity(ctx context.Context, in NewAccount, identity Identity) (Account, error) {
	if err := ctx.Err(); err != nil {
		return Account{}, err
	}
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Account{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.identities[identityKey(identity.Provider, identity.Subject)]; ok {
		return Account{}, ErrIdentityTaken
	}
	account, err := s.createAccountLocked(in)
	if err != nil {
		return Account{}, err
	}
	identity.AccountID = account.ID
	identity.CreatedAt = account.CreatedAt
	s.identities[identityKey(identity.Provider, identity.Subject)] = identity
	return account, nil
}

// IdentityByProviderSubject implements IdentityStore.
func (s *MemoryStore) IdentityByProviderSubject(ctx context.Context, provider, subject string) (Identity, error) {
	if err := ctx.Err(); err != nil {
		return Identity{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	identity, ok := s.identities[identityKey(provider, subject)]
	if !ok {
		return Identity{}, ErrNotFound
	}
	return identity, nil
}

// IdentitiesByAccount implements IdentityStore.
func (s *MemoryStore) IdentitiesByAccount(ctx context.Context, accountID string) ([]Identity, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	identities := make([]Identity, 0)
	for _, identity := range s.identities {
		if identity.AccountID == accountID {
			identities = append(identities, identity)
		}
	}
	sort.Slice(identities, func(i, j int) bool {
		if identities[i].CreatedAt.Equal(identities[j].CreatedAt) {
			return identityKey(identities[i].Provider, identities[i].Subject) < identityKey(identities[j].Provider, identities[j].Subject)
		}
		return identities[i].CreatedAt.Before(identities[j].CreatedAt)
	})
	return identities, nil
}

// LinkIdentity implements IdentityStore.
func (s *MemoryStore) LinkIdentity(ctx context.Context, accountID string, identity Identity) (Identity, error) {
	if err := ctx.Err(); err != nil {
		return Identity{}, err
	}
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Identity{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[accountID]; !ok {
		return Identity{}, ErrNotFound
	}
	key := identityKey(identity.Provider, identity.Subject)
	if _, ok := s.identities[key]; ok {
		return Identity{}, ErrIdentityTaken
	}
	identity.AccountID = accountID
	identity.CreatedAt = time.Now()
	s.identities[key] = identity
	return identity, nil
}

// UnlinkIdentity implements IdentityStore.
func (s *MemoryStore) UnlinkIdentity(ctx context.Context, accountID, provider, subject string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := identityKey(provider, subject)
	identity, ok := s.identities[key]
	if !ok || identity.AccountID != accountID {
		return ErrNotFound
	}
	delete(s.identities, key)
	return nil
}

// CreateAPIKey implements APIKeyStore.
func (s *MemoryStore) CreateAPIKey(ctx context.Context, key APIKey) (APIKey, error) {
	if err := ctx.Err(); err != nil {
		return APIKey{}, err
	}
	if key.ID == "" || key.AccountID == "" || key.Hash == "" {
		return APIKey{}, errors.New("auth: invalid api key")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[key.AccountID]; !ok {
		return APIKey{}, ErrNotFound
	}
	if _, ok := s.apiKeyByHash[key.Hash]; ok {
		return APIKey{}, errors.New("auth: duplicate api key")
	}
	s.apiKeys[key.ID] = key
	s.apiKeyByHash[key.Hash] = key.ID
	return key, nil
}

// APIKeyByHash implements APIKeyStore.
func (s *MemoryStore) APIKeyByHash(ctx context.Context, hash string) (APIKey, error) {
	if err := ctx.Err(); err != nil {
		return APIKey{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.apiKeyByHash[hash]
	if !ok {
		return APIKey{}, ErrNotFound
	}
	key, ok := s.apiKeys[id]
	if !ok {
		return APIKey{}, ErrNotFound
	}
	return key, nil
}

// APIKeysByAccount implements APIKeyStore.
func (s *MemoryStore) APIKeysByAccount(ctx context.Context, accountID string) ([]APIKey, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]APIKey, 0)
	for _, key := range s.apiKeys {
		if key.AccountID == accountID {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].CreatedAt.Equal(keys[j].CreatedAt) {
			return keys[i].ID > keys[j].ID
		}
		return keys[i].CreatedAt.After(keys[j].CreatedAt)
	})
	return keys, nil
}

// DeleteAPIKey implements APIKeyStore.
func (s *MemoryStore) DeleteAPIKey(ctx context.Context, accountID, keyID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.apiKeys[keyID]
	if !ok || key.AccountID != accountID {
		return ErrNotFound
	}
	delete(s.apiKeys, keyID)
	delete(s.apiKeyByHash, key.Hash)
	return nil
}

// TouchAPIKey implements APIKeyStore.
func (s *MemoryStore) TouchAPIKey(ctx context.Context, keyID string, at time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.apiKeys[keyID]
	if !ok {
		return ErrNotFound
	}
	key.LastUsedAt = at
	s.apiKeys[keyID] = key
	return nil
}

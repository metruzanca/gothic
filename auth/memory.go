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
	apiKeys      map[string]APIKey
	apiKeyByHash map[string]string
}

// NewMemoryStore returns an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		accounts:     map[string]Account{},
		byEmail:      map[string]string{},
		passwords:    map[string]string{},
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
	if _, ok := s.byEmail[email]; ok {
		return Account{}, ErrEmailTaken
	}
	account := Account{
		ID:        newID(),
		Email:     email,
		Name:      strings.TrimSpace(in.Name),
		CreatedAt: time.Now(),
	}
	s.accounts[account.ID] = account
	s.byEmail[email] = account.ID
	s.passwords[account.ID] = hash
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

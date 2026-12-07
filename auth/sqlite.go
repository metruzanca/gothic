package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var sqliteSchema = []string{
	`CREATE TABLE IF NOT EXISTS gothic_accounts (
		id         TEXT PRIMARY KEY,
		email      TEXT UNIQUE,
		name       TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS gothic_passwords (
		account_id TEXT PRIMARY KEY REFERENCES gothic_accounts(id) ON DELETE CASCADE,
		hash       TEXT NOT NULL,
		updated_at INTEGER NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS gothic_identities (
		provider       TEXT NOT NULL,
		subject        TEXT NOT NULL,
		account_id     TEXT NOT NULL REFERENCES gothic_accounts(id) ON DELETE CASCADE,
		email          TEXT NOT NULL DEFAULT '',
		email_verified INTEGER NOT NULL DEFAULT 0,
		name           TEXT NOT NULL DEFAULT '',
		avatar_url     TEXT NOT NULL DEFAULT '',
		created_at     INTEGER NOT NULL,
		PRIMARY KEY (provider, subject)
	)`,
	`CREATE INDEX IF NOT EXISTS gothic_identities_account ON gothic_identities(account_id)`,
	`CREATE TABLE IF NOT EXISTS gothic_api_keys (
		id           TEXT PRIMARY KEY,
		account_id   TEXT NOT NULL REFERENCES gothic_accounts(id) ON DELETE CASCADE,
		name         TEXT NOT NULL,
		prefix       TEXT NOT NULL,
		hash         TEXT NOT NULL UNIQUE,
		scopes       TEXT NOT NULL DEFAULT '[]',
		expires_at   INTEGER,
		last_used_at INTEGER,
		created_at   INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS gothic_api_keys_account ON gothic_api_keys(account_id)`,
}

// SQLiteStore is a reference adapter for SQLite. It creates the gothic_*
// tables when they are missing. Other databases implement the store
// interfaces directly.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates the tables and returns a store backed by db.
func NewSQLiteStore(db *sql.DB) (*SQLiteStore, error) {
	if db == nil {
		return nil, fmt.Errorf("auth: nil database")
	}
	for _, statement := range sqliteSchema {
		if _, err := db.Exec(statement); err != nil {
			return nil, fmt.Errorf("auth: create schema: %w", err)
		}
	}
	return &SQLiteStore{db: db}, nil
}

// AccountByID implements AccountStore.
func (s *SQLiteStore) AccountByID(ctx context.Context, id string) (Account, error) {
	return scanAccount(s.db.QueryRowContext(ctx,
		`SELECT id, email, name, created_at FROM gothic_accounts WHERE id = ?`, id))
}

// AccountByEmail implements AccountStore.
func (s *SQLiteStore) AccountByEmail(ctx context.Context, email string) (Account, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return Account{}, ErrNotFound
	}
	return scanAccount(s.db.QueryRowContext(ctx,
		`SELECT id, email, name, created_at FROM gothic_accounts WHERE email = ?`, email))
}

// CreateAccountWithPassword implements PasswordStore.
func (s *SQLiteStore) CreateAccountWithPassword(ctx context.Context, in NewAccount, hash string) (Account, error) {
	email := NormalizeEmail(in.Email)
	if email == "" {
		return Account{}, ErrInvalidEmail
	}
	account := Account{
		ID:        newID(),
		Email:     email,
		Name:      strings.TrimSpace(in.Name),
		CreatedAt: time.Now(),
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO gothic_accounts (id, email, name, created_at) VALUES (?, ?, ?, ?)`,
		account.ID, nullableEmail(account.Email), account.Name, account.CreatedAt.Unix(),
	); err != nil {
		if isUniqueViolation(err) {
			return Account{}, ErrEmailTaken
		}
		return Account{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO gothic_passwords (account_id, hash, updated_at) VALUES (?, ?, ?)`,
		account.ID, hash, account.CreatedAt.Unix(),
	); err != nil {
		return Account{}, err
	}
	if err := tx.Commit(); err != nil {
		return Account{}, err
	}
	return account, nil
}

// PasswordHash implements PasswordStore.
func (s *SQLiteStore) PasswordHash(ctx context.Context, accountID string) (string, error) {
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT hash FROM gothic_passwords WHERE account_id = ?`, accountID,
	).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return hash, nil
}

// SetPassword implements PasswordStore.
func (s *SQLiteStore) SetPassword(ctx context.Context, accountID, hash string) error {
	var exists int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM gothic_accounts WHERE id = ?`, accountID,
	).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO gothic_passwords (account_id, hash, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(account_id) DO UPDATE SET hash = excluded.hash, updated_at = excluded.updated_at`,
		accountID, hash, time.Now().Unix(),
	)
	return err
}

// CreateAccountWithIdentity implements IdentityStore.
func (s *SQLiteStore) CreateAccountWithIdentity(ctx context.Context, in NewAccount, identity Identity) (Account, error) {
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Account{}, err
	}
	account := Account{
		ID:        newID(),
		Email:     NormalizeEmail(in.Email),
		Name:      strings.TrimSpace(in.Name),
		CreatedAt: time.Now(),
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO gothic_accounts (id, email, name, created_at) VALUES (?, ?, ?, ?)`,
		account.ID, nullableEmail(account.Email), account.Name, account.CreatedAt.Unix(),
	); err != nil {
		if isUniqueViolation(err) {
			return Account{}, ErrEmailTaken
		}
		return Account{}, err
	}
	identity.AccountID = account.ID
	identity.CreatedAt = account.CreatedAt
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO gothic_identities (provider, subject, account_id, email, email_verified, name, avatar_url, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		identity.Provider, identity.Subject, identity.AccountID, identity.Email,
		boolInt(identity.EmailVerified), identity.Name, identity.AvatarURL, identity.CreatedAt.Unix(),
	); err != nil {
		if isUniqueViolation(err) {
			return Account{}, ErrIdentityTaken
		}
		return Account{}, err
	}
	if err := tx.Commit(); err != nil {
		return Account{}, err
	}
	return account, nil
}

// IdentityByProviderSubject implements IdentityStore.
func (s *SQLiteStore) IdentityByProviderSubject(ctx context.Context, provider, subject string) (Identity, error) {
	return scanIdentity(s.db.QueryRowContext(ctx,
		`SELECT provider, subject, account_id, email, email_verified, name, avatar_url, created_at
		 FROM gothic_identities WHERE provider = ? AND subject = ?`, provider, subject,
	))
}

// IdentitiesByAccount implements IdentityStore.
func (s *SQLiteStore) IdentitiesByAccount(ctx context.Context, accountID string) ([]Identity, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT provider, subject, account_id, email, email_verified, name, avatar_url, created_at
		 FROM gothic_identities WHERE account_id = ? ORDER BY created_at ASC, provider ASC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	identities := make([]Identity, 0)
	for rows.Next() {
		identity, err := scanIdentity(rows)
		if err != nil {
			return nil, err
		}
		identities = append(identities, identity)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return identities, nil
}

// LinkIdentity implements IdentityStore.
func (s *SQLiteStore) LinkIdentity(ctx context.Context, accountID string, identity Identity) (Identity, error) {
	identity, err := normalizeIdentity(identity)
	if err != nil {
		return Identity{}, err
	}
	var exists int
	if err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM gothic_accounts WHERE id = ?`, accountID,
	).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Identity{}, ErrNotFound
		}
		return Identity{}, err
	}
	identity.AccountID = accountID
	identity.CreatedAt = time.Now()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO gothic_identities (provider, subject, account_id, email, email_verified, name, avatar_url, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		identity.Provider, identity.Subject, identity.AccountID, identity.Email,
		boolInt(identity.EmailVerified), identity.Name, identity.AvatarURL, identity.CreatedAt.Unix(),
	); err != nil {
		if isUniqueViolation(err) {
			return Identity{}, ErrIdentityTaken
		}
		return Identity{}, err
	}
	return identity, nil
}

// UnlinkIdentity implements IdentityStore.
func (s *SQLiteStore) UnlinkIdentity(ctx context.Context, accountID, provider, subject string) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM gothic_identities WHERE account_id = ? AND provider = ? AND subject = ?`,
		accountID, provider, subject,
	)
	if err != nil {
		return err
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if removed == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateAPIKey implements APIKeyStore.
func (s *SQLiteStore) CreateAPIKey(ctx context.Context, key APIKey) (APIKey, error) {
	scopes, err := json.Marshal(key.Scopes)
	if err != nil {
		return APIKey{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO gothic_api_keys (id, account_id, name, prefix, hash, scopes, expires_at, last_used_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		key.ID, key.AccountID, key.Name, key.Prefix, key.Hash, string(scopes),
		nullableTime(key.ExpiresAt), nullableTime(key.LastUsedAt), key.CreatedAt.Unix(),
	)
	if err != nil {
		return APIKey{}, err
	}
	return key, nil
}

// APIKeyByHash implements APIKeyStore.
func (s *SQLiteStore) APIKeyByHash(ctx context.Context, hash string) (APIKey, error) {
	return scanAPIKey(s.db.QueryRowContext(ctx,
		`SELECT id, account_id, name, prefix, hash, scopes, expires_at, last_used_at, created_at
		 FROM gothic_api_keys WHERE hash = ?`, hash,
	))
}

// APIKeysByAccount implements APIKeyStore.
func (s *SQLiteStore) APIKeysByAccount(ctx context.Context, accountID string) ([]APIKey, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, account_id, name, prefix, hash, scopes, expires_at, last_used_at, created_at
		 FROM gothic_api_keys WHERE account_id = ? ORDER BY created_at DESC, id DESC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := make([]APIKey, 0)
	for rows.Next() {
		key, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}

// DeleteAPIKey implements APIKeyStore.
func (s *SQLiteStore) DeleteAPIKey(ctx context.Context, accountID, keyID string) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM gothic_api_keys WHERE id = ? AND account_id = ?`, keyID, accountID,
	)
	if err != nil {
		return err
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if removed == 0 {
		return ErrNotFound
	}
	return nil
}

// TouchAPIKey implements APIKeyStore.
func (s *SQLiteStore) TouchAPIKey(ctx context.Context, keyID string, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE gothic_api_keys SET last_used_at = ? WHERE id = ?`, at.Unix(), keyID,
	)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAccount(row rowScanner) (Account, error) {
	var (
		account Account
		email   sql.NullString
		created int64
	)
	if err := row.Scan(&account.ID, &email, &account.Name, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Account{}, ErrNotFound
		}
		return Account{}, err
	}
	if email.Valid {
		account.Email = email.String
	}
	account.CreatedAt = time.Unix(created, 0)
	return account, nil
}

func scanIdentity(row rowScanner) (Identity, error) {
	var (
		identity Identity
		verified int
		created  int64
	)
	if err := row.Scan(&identity.Provider, &identity.Subject, &identity.AccountID, &identity.Email, &verified, &identity.Name, &identity.AvatarURL, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Identity{}, ErrNotFound
		}
		return Identity{}, err
	}
	identity.EmailVerified = verified != 0
	identity.CreatedAt = time.Unix(created, 0)
	return identity, nil
}

func scanAPIKey(row rowScanner) (APIKey, error) {
	var (
		key       APIKey
		scopes    string
		expires   sql.NullInt64
		lastUsed  sql.NullInt64
		createdAt int64
	)
	if err := row.Scan(&key.ID, &key.AccountID, &key.Name, &key.Prefix, &key.Hash, &scopes, &expires, &lastUsed, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return APIKey{}, ErrNotFound
		}
		return APIKey{}, err
	}
	if scopes != "" {
		if err := json.Unmarshal([]byte(scopes), &key.Scopes); err != nil {
			return APIKey{}, err
		}
	}
	if expires.Valid {
		key.ExpiresAt = time.Unix(expires.Int64, 0)
	}
	if lastUsed.Valid {
		key.LastUsedAt = time.Unix(lastUsed.Int64, 0)
	}
	key.CreatedAt = time.Unix(createdAt, 0)
	return key, nil
}

func nullableTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.Unix()
}

func nullableEmail(email string) any {
	if email == "" {
		return nil
	}
	return email
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}

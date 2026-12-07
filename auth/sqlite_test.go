package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/metruzanca/gothic/auth"
	_ "modernc.org/sqlite"
)

func TestSQLiteStore(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	store, err := auth.NewSQLiteStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	hash, err := auth.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	account, err := store.CreateAccountWithPassword(ctx, auth.NewAccount{Email: "Ada@Example.com", Name: "Ada"}, hash)
	if err != nil {
		t.Fatal(err)
	}
	if account.Email != "ada@example.com" {
		t.Fatalf("email = %q", account.Email)
	}
	if _, err := store.CreateAccountWithPassword(ctx, auth.NewAccount{Email: "ada@example.com"}, hash); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("duplicate error = %v", err)
	}
	found, err := store.AccountByEmail(ctx, "ADA@example.com")
	if err != nil || found.ID != account.ID {
		t.Fatalf("by email = %#v %v", found, err)
	}
	stored, err := store.PasswordHash(ctx, account.ID)
	if err != nil || stored != hash {
		t.Fatalf("password = %q %v", stored, err)
	}
	if _, err := store.PasswordHash(ctx, "missing"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("missing password error = %v", err)
	}
	if err := store.SetPassword(ctx, "missing", hash); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("set missing password error = %v", err)
	}
	newHash, err := auth.HashPassword("new secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetPassword(ctx, account.ID, newHash); err != nil {
		t.Fatal(err)
	}
	stored, err = store.PasswordHash(ctx, account.ID)
	if err != nil || stored != newHash {
		t.Fatalf("updated password = %q %v", stored, err)
	}

	key := auth.APIKey{
		ID:        "key-1",
		AccountID: account.ID,
		Name:      "cli",
		Prefix:    "gth_abcd",
		Hash:      "hash-1",
		Scopes:    []string{"read"},
		CreatedAt: time.Now(),
	}
	if _, err := store.CreateAPIKey(ctx, key); err != nil {
		t.Fatal(err)
	}
	foundKey, err := store.APIKeyByHash(ctx, "hash-1")
	if err != nil || foundKey.ID != key.ID || len(foundKey.Scopes) != 1 || foundKey.Scopes[0] != "read" {
		t.Fatalf("key = %#v %v", foundKey, err)
	}
	keys, err := store.APIKeysByAccount(ctx, account.ID)
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys = %#v %v", keys, err)
	}
	if err := store.TouchAPIKey(ctx, key.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteAPIKey(ctx, "other", key.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("wrong account error = %v", err)
	}
	if err := store.DeleteAPIKey(ctx, account.ID, key.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.APIKeyByHash(ctx, "hash-1"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("deleted key error = %v", err)
	}
}

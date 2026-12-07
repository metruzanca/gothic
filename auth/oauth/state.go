package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"time"
)

const stateKey = "gothic_oauth"

const stateTTL = 10 * time.Minute

type stateRecord struct {
	Provider  string    `json:"provider"`
	State     string    `json:"state"`
	Verifier  string    `json:"verifier"`
	Nonce     string    `json:"nonce,omitempty"`
	Link      bool      `json:"link,omitempty"`
	AccountID string    `json:"account_id,omitempty"`
	Next      string    `json:"next,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func newStateRecord(provider string) (stateRecord, error) {
	state, err := randomToken()
	if err != nil {
		return stateRecord{}, err
	}
	verifier, err := randomToken()
	if err != nil {
		return stateRecord{}, err
	}
	return stateRecord{
		Provider:  provider,
		State:     state,
		Verifier:  verifier,
		CreatedAt: time.Now(),
	}, nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func equalState(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func encodeState(record stateRecord) (string, error) {
	raw, err := json.Marshal(record)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func decodeState(raw string) (stateRecord, error) {
	var record stateRecord
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		return stateRecord{}, err
	}
	return record, nil
}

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

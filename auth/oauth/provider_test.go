package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

func TestFetchGitHubUsesPrimaryVerifiedEmail(t *testing.T) {
	old := githubAPIBase
	defer func() { githubAPIBase = old }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("authorization = %q", got)
		}
		switch r.URL.Path {
		case "/user":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":         42,
				"login":      "ada",
				"name":       "",
				"email":      "public@example.com",
				"avatar_url": "https://example.com/ada.png",
			})
		case "/user/emails":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"email": "public@example.com", "primary": false, "verified": true},
				{"email": "ada@example.com", "primary": true, "verified": true},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	githubAPIBase = server.URL

	identity, err := fetchGitHub(context.Background(), server.Client(), &oauth2.Token{AccessToken: "token"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if identity.Subject != "42" || identity.Name != "ada" || identity.Email != "ada@example.com" || !identity.EmailVerified {
		t.Fatalf("identity = %#v", identity)
	}
}

func TestFetchDiscord(t *testing.T) {
	old := discordAPIBase
	defer func() { discordAPIBase = old }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/@me" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":          "123",
			"username":    "ada",
			"global_name": "",
			"email":       "ada@example.com",
			"verified":    true,
			"avatar":      "abc",
		})
	}))
	defer server.Close()
	discordAPIBase = server.URL

	identity, err := fetchDiscord(context.Background(), server.Client(), &oauth2.Token{AccessToken: "token"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if identity.Subject != "123" || identity.Name != "ada" || identity.Email != "ada@example.com" || !identity.EmailVerified {
		t.Fatalf("identity = %#v", identity)
	}
	if identity.AvatarURL != "https://cdn.discordapp.com/avatars/123/abc.png" {
		t.Fatalf("avatar = %q", identity.AvatarURL)
	}
}

func TestSafeNext(t *testing.T) {
	cases := map[string]string{
		"":                     "",
		"/settings":            "/settings",
		"/settings?tab=keys":   "/settings?tab=keys",
		"https://evil.example": "",
		"//evil.example":       "",
		`/\\evil.example`:      "",
	}
	for input, want := range cases {
		if got := safeNext(input); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", input, got, want)
		}
	}
}

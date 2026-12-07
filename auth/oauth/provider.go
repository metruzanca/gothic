package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"

	"github.com/metruzanca/gothic/auth"
)

// Config is the provider-independent OAuth client configuration.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// OIDCConfig configures an OpenID Connect provider.
type OIDCConfig struct {
	Name         string
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// ExchangeFunc exchanges an authorization code for a token.
type ExchangeFunc func(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)

// FetchFunc loads an identity from a token. idToken is set for OIDC
// providers and nil for plain OAuth 2.0 providers.
type FetchFunc func(ctx context.Context, client *http.Client, token *oauth2.Token, idToken *oidc.IDToken) (auth.Identity, error)

// Provider is one OAuth 2.0 or OpenID Connect provider.
type Provider struct {
	Name       string
	OAuth2     oauth2.Config
	Verifier   *oidc.IDTokenVerifier
	Fetch      FetchFunc
	Exchange   ExchangeFunc
	HTTPClient *http.Client
}

func (p *Provider) exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	if p.Exchange != nil {
		return p.Exchange(ctx, code, opts...)
	}
	return p.OAuth2.Exchange(ctx, code, opts...)
}

func (p *Provider) client() *http.Client {
	if p.HTTPClient != nil {
		return p.HTTPClient
	}
	return http.DefaultClient
}

// Google returns a Google OIDC provider. Discovery happens immediately, so a
// network failure is returned from the constructor.
func Google(ctx context.Context, cfg Config) (*Provider, error) {
	return OIDC(ctx, OIDCConfig{
		Name:         "google",
		Issuer:       "https://accounts.google.com",
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes:       cfg.Scopes,
	})
}

// OIDC returns a provider discovered from cfg.Issuer.
func OIDC(ctx context.Context, cfg OIDCConfig) (*Provider, error) {
	if strings.TrimSpace(cfg.Issuer) == "" {
		return nil, errors.New("auth/oauth: issuer is required")
	}
	discovered, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("auth/oauth: discover %s: %w", cfg.Issuer, err)
	}
	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = "oidc"
	}
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{oidc.ScopeOpenID, "email", "profile"}
	}
	return &Provider{
		Name: name,
		OAuth2: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint:     discovered.Endpoint(),
		},
		Verifier: discovered.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		Fetch:    fetchOIDC,
	}, nil
}

// GitHub returns a plain OAuth 2.0 provider. It reads the primary verified
// email from the GitHub API.
func GitHub(cfg Config) *Provider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read:user", "user:email"}
	}
	return &Provider{
		Name: "github",
		OAuth2: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint:     github.Endpoint,
		},
		Fetch: fetchGitHub,
	}
}

// Discord returns a plain OAuth 2.0 provider.
func Discord(cfg Config) *Provider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"identify", "email"}
	}
	return &Provider{
		Name: "discord",
		OAuth2: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
		},
		Fetch: fetchDiscord,
	}
}

type oidcClaims struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func fetchOIDC(_ context.Context, _ *http.Client, _ *oauth2.Token, idToken *oidc.IDToken) (auth.Identity, error) {
	if idToken == nil {
		return auth.Identity{}, errors.New("auth/oauth: missing id token")
	}
	var claims oidcClaims
	if err := idToken.Claims(&claims); err != nil {
		return auth.Identity{}, err
	}
	subject := claims.Subject
	if subject == "" {
		subject = idToken.Subject
	}
	return auth.Identity{
		Subject:       subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		Name:          claims.Name,
		AvatarURL:     claims.Picture,
	}, nil
}

var githubAPIBase = "https://api.github.com"

func fetchGitHub(ctx context.Context, client *http.Client, token *oauth2.Token, _ *oidc.IDToken) (auth.Identity, error) {
	var user struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := getJSON(ctx, client, githubAPIBase+"/user", token.AccessToken, &user); err != nil {
		return auth.Identity{}, err
	}
	identity := auth.Identity{
		Subject:   strconv.FormatInt(user.ID, 10),
		Name:      user.Name,
		Email:     user.Email,
		AvatarURL: user.AvatarURL,
	}
	if identity.Name == "" {
		identity.Name = user.Login
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := getJSON(ctx, client, githubAPIBase+"/user/emails", token.AccessToken, &emails); err == nil {
		for _, email := range emails {
			if email.Primary && email.Verified {
				identity.Email = email.Email
				identity.EmailVerified = true
				break
			}
		}
	}
	return identity, nil
}

var discordAPIBase = "https://discord.com/api"

func fetchDiscord(ctx context.Context, client *http.Client, token *oauth2.Token, _ *oidc.IDToken) (auth.Identity, error) {
	var user struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Email      string `json:"email"`
		Verified   bool   `json:"verified"`
		Avatar     string `json:"avatar"`
	}
	if err := getJSON(ctx, client, discordAPIBase+"/users/@me", token.AccessToken, &user); err != nil {
		return auth.Identity{}, err
	}
	name := user.GlobalName
	if name == "" {
		name = user.Username
	}
	avatar := ""
	if user.Avatar != "" {
		avatar = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", user.ID, user.Avatar)
	}
	return auth.Identity{
		Subject:       user.ID,
		Name:          name,
		Email:         user.Email,
		EmailVerified: user.Verified,
		AvatarURL:     avatar,
	}, nil
}

func getJSON(ctx context.Context, client *http.Client, endpoint, token string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gothic-auth")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("auth/oauth: %s returned %d: %s", endpoint, res.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(res.Body).Decode(out)
}

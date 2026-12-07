package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/metruzanca/gothic/gothicest"
	_ "modernc.org/sqlite"
)

func newTestServer(t *testing.T) *gothicest.TestServer {
	t.Helper()
	db, err := openDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := newServer(db)
	if err != nil {
		t.Fatal(err)
	}
	return gothicest.NewTestServer(t, s)
}

var (
	tokenPattern  = regexp.MustCompile(`name="csrf_token" value="([^"]+)"`)
	secretPattern = regexp.MustCompile(`<code class="secret">([^<]+)</code>`)
	idPattern     = regexp.MustCompile(`name="id" value="([^"]+)"`)
)

func tokenFrom(t *testing.T, body string) string {
	t.Helper()
	match := tokenPattern.FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("no csrf token in\n%s", body)
	}
	return match[1]
}

func postForm(t *testing.T, ts *gothicest.TestServer, path string, values url.Values) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return ts.Do(req)
}

func TestLoginLogoutFlow(t *testing.T) {
	ts := newTestServer(t)

	loginPage := ts.Body(ts.Get("/login"))
	token := tokenFrom(t, loginPage)
	if !strings.Contains(loginPage, "Sign in") {
		t.Fatalf("login page missing heading\n%s", loginPage)
	}

	res := postForm(t, ts, "/login", url.Values{
		"email":      {demoEmail},
		"password":   {demoPassword},
		"csrf_token": {token},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Hello, Demo") {
		t.Fatalf("login = %d\n%s", res.StatusCode, body)
	}

	token = tokenFrom(t, body)
	res = postForm(t, ts, "/logout", url.Values{"csrf_token": {token}})
	body = ts.Body(res)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Sign in") {
		t.Fatalf("logout = %d\n%s", res.StatusCode, body)
	}
}

func TestLoginRequiresCSRF(t *testing.T) {
	ts := newTestServer(t)
	ts.Body(ts.Get("/login"))
	res := postForm(t, ts, "/login", url.Values{
		"email":    {demoEmail},
		"password": {demoPassword},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403\n%s", res.StatusCode, body)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	ts := newTestServer(t)
	token := tokenFrom(t, ts.Body(ts.Get("/login")))
	res := postForm(t, ts, "/login", url.Values{
		"email":      {demoEmail},
		"password":   {"wrong"},
		"csrf_token": {token},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200\n%s", res.StatusCode, body)
	}
	if !strings.Contains(body, "do not match") {
		t.Fatalf("missing error message\n%s", body)
	}
}

func TestRegisterFlow(t *testing.T) {
	ts := newTestServer(t)
	token := tokenFrom(t, ts.Body(ts.Get("/register")))
	res := postForm(t, ts, "/register", url.Values{
		"email":      {"ada@example.com"},
		"name":       {"Ada"},
		"password":   {"correct horse"},
		"csrf_token": {token},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Hello, Ada") {
		t.Fatalf("register = %d\n%s", res.StatusCode, body)
	}
}

func TestRegisterRejectsWeakPassword(t *testing.T) {
	ts := newTestServer(t)
	token := tokenFrom(t, ts.Body(ts.Get("/register")))
	res := postForm(t, ts, "/register", url.Values{
		"email":      {"ada@example.com"},
		"name":       {"Ada"},
		"password":   {"short"},
		"csrf_token": {token},
	})
	body := ts.Body(res)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Use at least 8 characters") {
		t.Fatalf("register = %d\n%s", res.StatusCode, body)
	}
}

func TestProtectedPageRedirects(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	res := ts.Get("/")
	ts.Body(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", res.StatusCode)
	}
	if got := res.Header.Get("Location"); !strings.HasPrefix(got, "/login?next=") {
		t.Fatalf("location = %q", got)
	}
}

func TestAPIKeyFlow(t *testing.T) {
	ts := newTestServer(t)
	token := tokenFrom(t, ts.Body(ts.Get("/login")))
	home := ts.Body(postForm(t, ts, "/login", url.Values{
		"email":      {demoEmail},
		"password":   {demoPassword},
		"csrf_token": {token},
	}))
	if !strings.Contains(home, "Hello, Demo") {
		t.Fatalf("login failed\n%s", home)
	}

	token = tokenFrom(t, home)
	home = ts.Body(postForm(t, ts, "/keys", url.Values{
		"name":       {"cli"},
		"scopes":     {apiScope},
		"csrf_token": {token},
	}))
	secret := secretPattern.FindStringSubmatch(home)
	if secret == nil {
		t.Fatalf("no api key in\n%s", home)
	}
	keyID := idPattern.FindStringSubmatch(home)
	if keyID == nil {
		t.Fatalf("no key id in\n%s", home)
	}

	res := apiGet(t, ts, secret[1])
	body := ts.Body(res)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, demoEmail) {
		t.Fatalf("api = %d\n%s", res.StatusCode, body)
	}

	res = postForm(t, ts, "/keys/revoke", url.Values{
		"id":         {keyID[1]},
		"csrf_token": {token},
	})
	ts.Body(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("revoke = %d", res.StatusCode)
	}
	res = apiGet(t, ts, secret[1])
	ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked key = %d, want 401", res.StatusCode)
	}

	token = tokenFrom(t, ts.Body(ts.Get("/")))
	home = ts.Body(postForm(t, ts, "/keys", url.Values{
		"name":       {"other"},
		"scopes":     {"other"},
		"csrf_token": {token},
	}))
	secret = secretPattern.FindStringSubmatch(home)
	if secret == nil {
		t.Fatalf("no second api key in\n%s", home)
	}
	res = apiGet(t, ts, secret[1])
	ts.Body(res)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("wrong scope = %d, want 403", res.StatusCode)
	}

	res = ts.Get("/api/account")
	ts.Body(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous api = %d, want 401", res.StatusCode)
	}
}

func apiGet(t *testing.T, ts *gothicest.TestServer, key string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/api/account", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+key)
	return ts.Do(req)
}

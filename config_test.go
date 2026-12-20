package freeagent

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	t.Setenv("FREEAGENT_ACCESS_TOKEN", "ignored")
	t.Setenv("FREEAGENT_BASE_URL", "https://ignored.example/v2")
	for _, cfg := range []Config{{}, {AccessToken: "access", RefreshToken: "refresh"}, {AccessToken: "access", RefreshToken: "refresh", ClientID: "id"}, {AccessToken: "access", RefreshToken: "refresh", ClientSecret: "secret"}} {
		if _, err := NewClient(cfg); err == nil {
			t.Error("accepted incomplete credentials")
		}
	}
	c, err := NewClient(Config{AccessToken: "access"})
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPClient.Timeout != 30*time.Second || c.ResourceURL("/users") != DefaultBaseURL+"/users" {
		t.Fatal("unexpected defaults")
	}
	calls := 0
	c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls != 1 || r.Header.Get("Authorization") != "Bearer access" {
			t.Fatal("unexpected refresh or credentials")
		}
		return response(401, "expired"), nil
	})
	if err := c.APIRequest(t.Context(), "GET", "/users", nil, nil); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected 401, got %v", err)
	}
}

func TestTokensReturnsSnapshot(t *testing.T) {
	c := refreshClient(t, nil)
	snapshot := c.Tokens()
	snapshot.AccessToken = "changed"
	snapshot.RefreshToken = "changed"
	if got := c.Tokens(); got == snapshot || got != (Tokens{AccessToken: "old", RefreshToken: "refresh"}) {
		t.Fatal("changing a token snapshot affected the client")
	}
}

func TestInvalidBaseURL(t *testing.T) {
	for _, base := range []string{"/v2", "ftp://example.test/v2", "https://", "https://name@example.test/v2", "https://example.test/v2?key=value", "https://example.test/v2#fragment", "%zz"} {
		if _, err := NewClient(Config{AccessToken: "access", BaseURL: base}); err == nil {
			t.Errorf("accepted %q", base)
		}
	}
}

func TestClientEnvironments(t *testing.T) {
	const sandbox = "https://sandbox.example.test/v2"
	prod, err := NewClient(Config{AccessToken: "production"})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1, 3:
			if r.URL.String() != sandbox+"/token_endpoint" {
				t.Fatal("wrong OAuth environment")
			}
			return response(200, `{"access_token":"fresh","refresh_token":"refresh"}`), nil
		case 2, 4:
			if r.URL.String() != sandbox+"/users" {
				t.Fatal("wrong API environment")
			}
			if calls == 2 {
				return response(401, ""), nil
			}
			return response(200, "{}"), nil
		default:
			t.Fatal("unexpected request")
			return nil, nil
		}
	})}
	cfg := Config{BaseURL: sandbox + "/", ClientID: "id", ClientSecret: "secret", HTTPClient: h}
	tokens, err := ExchangeAuthorizationCode(t.Context(), cfg, "code", "https://app.example/callback")
	if err != nil {
		t.Fatal(err)
	}
	cfg.AccessToken, cfg.RefreshToken = tokens.AccessToken, tokens.RefreshToken
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.APIRequest(t.Context(), "GET", "/users", nil, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 4 || client.HTTPClient != h || prod.ResourceURL("users") != DefaultBaseURL+"/users" || prod.Tokens().AccessToken != "production" {
		t.Fatal("unexpected client state")
	}
}

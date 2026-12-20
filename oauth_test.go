package freeagent

import (
	"net/http"
	"testing"
)

func checkTokenRequest(t *testing.T, r *http.Request, grant string) {
	t.Helper()
	if r.Method != "POST" || r.URL.String() != BaseURL+"/token_endpoint" {
		t.Fatalf("unexpected token request: %s %s", r.Method, r.URL)
	}
	if got := r.UserAgent(); got != "freeagent-sdk-go" {
		t.Errorf("%s User-Agent = %q, want freeagent-sdk-go", grant, got)
	}
	id, secret, ok := r.BasicAuth()
	if !ok || id != "id" || secret != "secret" {
		t.Fatal("invalid client authentication")
	}
	defer r.Body.Close()
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	if r.PostForm.Get("grant_type") != grant {
		t.Errorf("expected %s grant", grant)
	}
}

func TestExchangeAndSaveAuthorizationCode(t *testing.T) {
	isolateCache(t)
	old := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = old })
	const redirect = "https://app.example.test/callback?source=api"
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"success", 200, `{"access_token":"access","refresh_token":"refresh"}`, false},
		{"rejected", 400, `{"error":"invalid_grant"}`, true},
		{"malformed", 200, "{", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http.DefaultClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				checkTokenRequest(t, r, "authorization_code")
				if r.PostForm.Get("code") != "a+b&c" || r.PostForm.Get("redirect_uri") != redirect {
					t.Error("incorrect code or redirect URI")
				}
				return response(tc.status, tc.body), nil
			})}
			want := tokenCache{AccessToken: "existing", RefreshToken: "existing-refresh"}
			if err := saveTokenCache(want); err != nil {
				t.Fatal(err)
			}
			err := ExchangeAndSaveAuthorizationCode("a+b&c", "id", "secret", redirect)
			if (err != nil) != tc.wantErr {
				t.Fatalf("exchange error = %v", err)
			}
			if !tc.wantErr {
				want = tokenCache{AccessToken: "access", RefreshToken: "refresh"}
			}
			if got, err := loadTokenCache(); err != nil || got != want {
				t.Errorf("unexpected cache after exchange: %v", err)
			}
		})
	}
}

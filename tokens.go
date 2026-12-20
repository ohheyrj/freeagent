package freeagent

import "context"

// Tokens holds OAuth credentials. Treat both fields as secrets.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// TokenStore persists refreshed credentials for one account and API environment.
// Save receives both tokens, even if the server only replaces the access token.
// Save should respect the shared refresh deadline. It runs before refresh
// completes and must not issue requests on the same client.
type TokenStore interface {
	Save(ctx context.Context, tokens Tokens) error
}

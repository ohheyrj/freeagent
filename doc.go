// Package freeagent provides an authenticated client for the FreeAgent API.
// Create a client with [NewClient] and pass it to resource packages such as
// users, invoices and bank. Each client has its own API URL and credentials.
//
// Applications supply credentials and handle storage. [ExchangeAuthorizationCode]
// returns initial tokens. Configure a [TokenStore] to persist refreshed tokens.
// The SDK does not read environment variables or access a local token cache.
package freeagent

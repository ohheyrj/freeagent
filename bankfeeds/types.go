package bankfeeds

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Feed describes a bank feed and its connection status. BankAccount is the
// destination account's URL. FeedType is "api" or "open_banking".
// SCAExpiresAt is the Strong Customer Authentication expiry timestamp, when
// provided for an API feed. It may be in the past.
type Feed struct {
	URL             string `json:"url"`
	BankAccount     string `json:"bank_account"`
	State           string `json:"state"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	FeedType        string `json:"feed_type"`
	BankServiceName string `json:"bank_service_name"`
	SCAExpiresAt    string `json:"sca_expires_at,omitempty"`
}

// ID extracts the internal numeric ID from the feed's URL without an HTTP request.
func (f Feed) ID() (string, error) {
	return validate.IDFromURL("bank feed", f.URL)
}

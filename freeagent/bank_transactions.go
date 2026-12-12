package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// BankTransactionAttachment describes an attachment returned on a bank
// transaction. FileSize is measured in bytes.
type BankTransactionAttachment struct {
	URL         string `json:"url"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	FileSize    int    `json:"file_size"`
}

// BankTransaction represents an entry on a FreeAgent bank account. Amount
// and UnexplainedAmount are decimal strings, and DatedOn uses YYYY-MM-DD.
// Explanations contains the explanations included in the API response, each
// with its own review status.
type BankTransaction struct {
	URL               string                       `json:"url"`
	Amount            string                       `json:"amount"`
	BankAccount       string                       `json:"bank_account"`
	DatedOn           string                       `json:"dated_on"`
	Description       string                       `json:"description"`
	UnexplainedAmount string                       `json:"unexplained_amount"`
	IsManual          bool                         `json:"is_manual"`
	TransactionID     string                       `json:"transaction_id"`
	Attachments       []BankTransactionAttachment  `json:"attachments"`
	Explanations      []BankTransactionExplanation `json:"bank_transaction_explanations,omitempty"`
	CreatedAt         string                       `json:"created_at"`
	UpdatedAt         string                       `json:"updated_at"`
}

// FetchAttachmentMap returns a set of transaction URLs whose explanations
// include at least one attachment URL. It does not inspect attachments on the
// transaction itself or download files.
func (c *Client) FetchAttachmentMap(accountID string) (map[string]bool, error) {
	explanations, err := c.ListBankTransactionExplanations(accountID)
	if err != nil {
		return nil, err
	}
	m := make(map[string]bool, len(explanations))
	for _, e := range explanations {
		if e.HasAttachment() {
			m[e.BankTransactionURL] = true
		}
	}
	return m, nil
}

var bankTransactionHeaders = map[string]string{
	"X-Api-Version": "2026-09-01",
}

// ListBankTransactionsOptions selects a bank account and optional transaction filters.
type ListBankTransactionsOptions struct {
	// AccountID is the required internal bank account ID, not its URL or account number.
	AccountID string
	// View is "all", "unexplained", "explained", "manual", "imported", or
	// "marked_for_review". Empty uses FreeAgent's default.
	View     string
	FromDate string // YYYY-MM-DD
	ToDate   string // YYYY-MM-DD
}

// ListBankTransactions fetches transactions for the specified bank account
// with automatic pagination.
func (c *Client) ListBankTransactions(opts ListBankTransactionsOptions) ([]BankTransaction, error) {
	if opts.AccountID == "" {
		return nil, fmt.Errorf("bank account ID is required")
	}

	q := url.Values{}
	q.Set("bank_account", BaseURL+"/bank_accounts/"+opts.AccountID)

	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "all", "unexplained", "explained", "manual", "imported", "marked_for_review":
		q.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid view %q (must be all, unexplained, explained, manual, imported or marked_for_review)", opts.View)
	}

	if opts.FromDate != "" {
		q.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		q.Set("to_date", opts.ToDate)
	}

	return Paginate[BankTransaction](c, "/bank_transactions?"+q.Encode(), "bank_transactions", bankTransactionHeaders)
}

// GetBankTransaction retrieves details of a given transaction ID.
// GetBankTransaction fetches one bank transaction by its internal numeric ID.
func (c *Client) GetBankTransaction(id string) (BankTransaction, error) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil || n == 0 {
		return BankTransaction{}, fmt.Errorf("invalid transaction ID: %q: must be a positive integer", id)
	}
	endpoint := "/bank_transactions/" + id

	var result struct {
		BankTransaction BankTransaction `json:"bank_transaction"`
	}

	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result, bankTransactionHeaders); err != nil {
		return BankTransaction{}, err
	}
	return result.BankTransaction, nil

}

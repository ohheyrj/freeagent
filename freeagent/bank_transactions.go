package freeagent

import (
	"fmt"
	"net/url"
)

type BankTransactionAttachment struct {
	URL         string `json:"url"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	FileSize    int    `json:"file_size"`
}

type BankTransaction struct {
	URL               string                      `json:"url"`
	Amount            string                      `json:"amount"`
	BankAccount       string                      `json:"bank_account"`
	DatedOn           string                      `json:"dated_on"`
	Description       string                      `json:"description"`
	UnexplainedAmount string                      `json:"unexplained_amount"`
	IsManual          bool                        `json:"is_manual"`
	TransactionID     string                      `json:"transaction_id"`
	Attachments       []BankTransactionAttachment `json:"attachments"`
	CreatedAt         string                      `json:"created_at"`
	UpdatedAt         string                      `json:"updated_at"`
}

type bankTransactionExplanation struct {
	BankTransaction string `json:"bank_transaction"`
	Attachment      *struct {
		URL string `json:"url"`
	} `json:"attachment"`
}

// FetchAttachmentMap returns a set of transaction URLs that have at least one attachment.
func (c *Client) FetchAttachmentMap(accountID string) (map[string]bool, error) {
	q := url.Values{}
	q.Set("bank_account", BaseURL+"/bank_accounts/"+accountID)
	explanations, err := Paginate[bankTransactionExplanation](c, "/bank_transaction_explanations?"+q.Encode(), "bank_transaction_explanations")
	if err != nil {
		return nil, err
	}
	m := make(map[string]bool, len(explanations))
	for _, e := range explanations {
		if e.Attachment != nil && e.Attachment.URL != "" {
			m[e.BankTransaction] = true
		}
	}
	return m, nil
}

var bankTransactionHeaders = map[string]string{
	"X-Api-Version": "2026-09-01",
}

// ListBankTransactionsOptions selects a bank account and optional transaction filters.
type ListBankTransactionsOptions struct {
	AccountID string
	View      string
	FromDate  string // YYYY-MM-DD
	ToDate    string // YYYY-MM-DD
}

// ListBankTransactions returns transactions for the specified bank account.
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

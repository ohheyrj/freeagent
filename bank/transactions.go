package bank

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ohheyrj/freeagent"
)

// FetchAttachmentMap returns a set of transaction URLs whose explanations
// include at least one attachment URL. It does not inspect attachments on the
// transaction itself or download files.
func FetchAttachmentMap(c *freeagent.Client, accountID string) (map[string]bool, error) {
	explanations, err := ListTransactionExplanations(c, accountID)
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

var transactionHeaders = map[string]string{
	"X-Api-Version": "2026-09-01",
}

// ListTransactions fetches transactions for the specified bank account
// with automatic pagination.
func ListTransactions(c *freeagent.Client, opts ListTransactionsOptions) ([]Transaction, error) {
	if opts.AccountID == "" {
		return nil, fmt.Errorf("bank account ID is required")
	}

	q := url.Values{}
	q.Set("bank_account", freeagent.BaseURL+"/bank_accounts/"+opts.AccountID)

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

	return freeagent.Paginate[Transaction](c, "/bank_transactions?"+q.Encode(), "bank_transactions", transactionHeaders)
}

// GetTransaction fetches one bank transaction by its internal numeric ID.
func GetTransaction(c *freeagent.Client, id string) (Transaction, error) {
	// TODO: Move ID validation to internal/validate.
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil || n == 0 {
		return Transaction{}, fmt.Errorf("invalid transaction ID: %q: must be a positive integer", id)
	}
	endpoint := "/bank_transactions/" + id

	var result struct {
		BankTransaction Transaction `json:"bank_transaction"`
	}

	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result, transactionHeaders); err != nil {
		return Transaction{}, err
	}
	return result.BankTransaction, nil

}

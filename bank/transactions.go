package bank

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// FetchAttachmentMap returns a set of transaction URLs whose explanations
// include at least one attachment URL. It does not inspect attachments on the
// transaction itself or download files.
func FetchAttachmentMap(ctx context.Context, c *freeagent.Client, accountID string) (map[string]bool, error) {
	explanations, err := ListTransactionExplanations(ctx, c, accountID)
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
func ListTransactions(ctx context.Context, c *freeagent.Client, opts ListTransactionsOptions) ([]Transaction, error) {
	if opts.AccountID == "" {
		return nil, fmt.Errorf("bank account ID is required")
	}

	q := url.Values{}
	q.Set("bank_account", c.ResourceURL("/bank_accounts/"+opts.AccountID))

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

	return freeagent.Paginate[Transaction](ctx, c, "/bank_transactions?"+q.Encode(), "bank_transactions", transactionHeaders)
}

// GetTransaction fetches one bank transaction by its internal numeric ID.
func GetTransaction(ctx context.Context, c *freeagent.Client, id string) (Transaction, error) {
	if err := validate.ID("transaction", id); err != nil {
		return Transaction{}, err
	}
	endpoint := "/bank_transactions/" + id

	var result struct {
		BankTransaction Transaction `json:"bank_transaction"`
	}

	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result, transactionHeaders); err != nil {
		return Transaction{}, err
	}
	return result.BankTransaction, nil

}

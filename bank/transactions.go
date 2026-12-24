package bank

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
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
	if err := validate.ID("bank account", opts.AccountID); err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("bank_account", c.ResourceURL(endpoint.BankAccounts+"/"+opts.AccountID))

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

	return freeagent.Paginate[Transaction](ctx, c, endpoint.BankTransactions+"?"+q.Encode(), "bank_transactions", transactionHeaders)
}

// GetTransaction fetches one bank transaction by its internal numeric ID.
func GetTransaction(ctx context.Context, c *freeagent.Client, id string) (Transaction, error) {
	if err := validate.ID("transaction", id); err != nil {
		return Transaction{}, err
	}
	path := endpoint.BankTransactions + "/" + id

	return response.Get[Transaction](ctx, c, path, "bank_transaction", transactionHeaders)
}

// DeleteTransaction removes a fully unexplained bank transaction by internal ID.
// FreeAgent documents a singular path for deletion, unlike the read endpoints.
func DeleteTransaction(ctx context.Context, c *freeagent.Client, transactionID string) error {
	return resource.Delete(ctx, c, "bank transaction", endpoint.BankTransactionDelete, transactionID)
}

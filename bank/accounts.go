package bank

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const accountsEndpoint = "/bank_accounts"

// ListAccounts fetches bank accounts with automatic pagination. An empty
// view uses FreeAgent's default. Other views are "standard_bank_accounts",
// "credit_card_accounts", and "paypal_accounts".
func ListAccounts(ctx context.Context, c *freeagent.Client, view string) ([]Account, error) {
	endpoint := "/bank_accounts"
	switch view {
	case "":
	case "standard_bank_accounts", "credit_card_accounts", "paypal_accounts":
		endpoint += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be standard_bank_accounts, credit_card_accounts or paypal_accounts)", view)
	}
	return freeagent.Paginate[Account](ctx, c, endpoint, "bank_accounts")
}

// DeleteAccount removes a bank account by its internal numeric ID.
func DeleteAccount(ctx context.Context, c *freeagent.Client, accountID string) error {
	return resource.Delete(ctx, c, "bank account", accountsEndpoint, accountID)
}

// Get fetches a bank account by its internal numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, accountID string) (Account, error) {
	if err := validate.ID("bank account", accountID); err != nil {
		return Account{}, err
	}

	path := accountsEndpoint + "/" + accountID

	result, err := response.Get[Account](ctx, c, path, "bank_account")
	if err != nil {
		return Account{}, fmt.Errorf("get bank account: %w", err)
	}
	return result, nil
}

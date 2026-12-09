package freeagent

import "fmt"

// BankAccount describes a FreeAgent bank account. Balances are decimal strings
// in the account's currency.
type BankAccount struct {
	URL            string `json:"url"`
	Type           string `json:"type"`
	Name           string `json:"name"`
	Currency       string `json:"currency"`
	IsPersonal     bool   `json:"is_personal"`
	IsPrimary      bool   `json:"is_primary"`
	Status         string `json:"status"`
	OpeningBalance string `json:"opening_balance"`
	CurrentBalance string `json:"current_balance"`
	BankName       string `json:"bank_name"`
	BankCode       string `json:"bank_code"`
	AccountNumber  string `json:"account_number"`
	SortCode       string `json:"sort_code"`
	IBAN           string `json:"iban"`
	BIC            string `json:"bic"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// ListBankAccounts fetches bank accounts with automatic pagination. An empty
// view uses FreeAgent's default. Other views are "standard_bank_accounts",
// "credit_card_accounts", and "paypal_accounts".
func (c *Client) ListBankAccounts(view string) ([]BankAccount, error) {
	endpoint := "/bank_accounts"
	switch view {
	case "":
	case "standard_bank_accounts", "credit_card_accounts", "paypal_accounts":
		endpoint += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be standard_bank_accounts, credit_card_accounts or paypal_accounts)", view)
	}
	return Paginate[BankAccount](c, endpoint, "bank_accounts")
}

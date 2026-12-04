package api

import "github.com/ohheyrj/freeagent/freeagent"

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

func ListBankAccounts(c *freeagent.Client, view string) ([]BankAccount, error) {
	endpoint := "/bank_accounts"
	if view != "" {
		endpoint += "?view=" + view
	}
	return freeagent.Paginate[BankAccount](c, endpoint, "bank_accounts")
}

package api

import "github.com/ohheyrj/freeagent/freeagent"

import "net/url"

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
func FetchAttachmentMap(c *freeagent.Client, accountID string) (map[string]bool, error) {
	q := url.Values{}
	q.Set("bank_account", freeagent.BaseURL+"/bank_accounts/"+accountID)
	explanations, err := freeagent.Paginate[bankTransactionExplanation](c, "/bank_transaction_explanations?"+q.Encode(), "bank_transaction_explanations")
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

func ListBankTransactions(c *freeagent.Client, accountID, view, fromDate, toDate string) ([]BankTransaction, error) {
	q := url.Values{}
	q.Set("bank_account", freeagent.BaseURL+"/bank_accounts/"+accountID)
	if view != "" {
		q.Set("view", view)
	}
	if fromDate != "" {
		q.Set("from_date", fromDate)
	}
	if toDate != "" {
		q.Set("to_date", toDate)
	}
	return freeagent.Paginate[BankTransaction](c, "/bank_transactions?"+q.Encode(), "bank_transactions", bankTransactionHeaders)
}

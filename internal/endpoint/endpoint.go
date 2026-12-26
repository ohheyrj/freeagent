// Package endpoint defines API paths relative to the configured FreeAgent base URL.
package endpoint

const (
	AccountLocks = "/account_locks"
	Attachments  = "/attachments"
	BalanceSheet = "/accounting/balance_sheet"
	BankAccounts = "/bank_accounts"
	BankFeeds    = "/bank_feeds"
	// FreeAgent documents a singular path only for deleting bank transactions.
	BankTransactionDelete       = "/bank_transaction"
	BankTransactionExplanations = "/bank_transaction_explanations"
	BankTransactions            = "/bank_transactions"
	Bills                       = "/bills"
	Categories                  = "/categories"
	Company                     = "/company"
	Contacts                    = "/contacts"
	CorporationTaxReturns       = "/corporation_tax_returns"
	Expenses                    = "/expenses"
	Invoices                    = "/invoices"
	JournalSets                 = "/journal_sets"
	Payroll                     = "/payroll"
	ProfitAndLossSummary        = "/accounting/profit_and_loss/summary"
	Projects                    = "/projects"
	RecurringInvoices           = "/recurring_invoices"
	Tasks                       = "/tasks"
	Timeslips                   = "/timeslips"
	Token                       = "/token_endpoint"
	TrialBalanceSummary         = "/accounting/trial_balance/summary"
	Users                       = "/users"
	VATReturns                  = "/vat_returns"
)

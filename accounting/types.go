package accounting

import "encoding/json"

// BalanceSheetAccount is an account and its signed debit total.
type BalanceSheetAccount struct {
	Name            string      `json:"name"`
	NominalCode     string      `json:"nominal_code"`
	TotalDebitValue json.Number `json:"total_debit_value"`
}

// BalanceSheet contains assets, liabilities, and owners' equity as of a date.
// Monetary amounts use [json.Number] to preserve decimal precision.
type BalanceSheet struct {
	AccountingPeriodStartDate string `json:"accounting_period_start_date"`
	AsAtDate                  string `json:"as_at_date"`
	Currency                  string `json:"currency"`

	CapitalAssets struct {
		Accounts     []BalanceSheetAccount `json:"accounts"`
		NetBookValue json.Number           `json:"net_book_value"`
	} `json:"capital_assets"`

	CurrentAssets struct {
		Accounts []BalanceSheetAccount `json:"accounts"`
	} `json:"current_assets"`

	CurrentLiabilities struct {
		Accounts []BalanceSheetAccount `json:"accounts"`
	} `json:"current_liabilities"`

	NetCurrentAssets json.Number `json:"net_current_assets"`
	TotalAssets      json.Number `json:"total_assets"`
	OwnersEquity     struct {
		Accounts       []BalanceSheetAccount `json:"accounts"`
		RetainedProfit json.Number           `json:"retained_profit"`
	} `json:"owners_equity"`
	TotalOwnersEquity json.Number `json:"total_owners_equity"`
}

// BalanceSheetOptions specifies an optional as-at date in YYYY-MM-DD format.
// Leave AsAtDate empty to use FreeAgent's default.
type BalanceSheetOptions struct {
	AsAtDate string
}

// ProfitAndLossLess is a deduction listed after operating profit in the summary.
type ProfitAndLossLess struct {
	Title string `json:"title"`
	Total string `json:"total"`
}

// ProfitAndLossSummary contains period totals and deductions. Monetary
// amounts are decimal strings.
type ProfitAndLossSummary struct {
	From                         string              `json:"from"`
	To                           string              `json:"to"`
	Income                       string              `json:"income"`
	Expenses                     string              `json:"expenses"`
	OperatingProfit              string              `json:"operating_profit"`
	RetainedProfit               string              `json:"retained_profit"`
	RetainedProfitBroughtForward string              `json:"retained_profit_brought_forward"`
	RetainedProfitCarriedForward string              `json:"retained_profit_carried_forward"`
	Less                         []ProfitAndLossLess `json:"less"`
}

// TrialBalanceSummaryItem is an account row in the trial balance. Total is a
// signed decimal string; DisplayNominalCode is the human-readable account code.
// BankAccount is the resource URL for a bank account row, when present.
type TrialBalanceSummaryItem struct {
	BankAccount        string `json:"bank_account,omitempty"`
	Category           string `json:"category"`
	NominalCode        string `json:"nominal_code"`
	DisplayNominalCode string `json:"display_nominal_code"`
	Name               string `json:"name"`
	Total              string `json:"total"`
}

// TrialBalanceSummaryOptions specifies optional dates in YYYY-MM-DD format.
// FromDate requires ToDate and must be on or before it.
type TrialBalanceSummaryOptions struct {
	FromDate string
	ToDate   string
}

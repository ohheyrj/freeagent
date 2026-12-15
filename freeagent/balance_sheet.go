package freeagent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// {
//     "balance_sheet": {
//         "accounting_period_start_date": "2023-03-01",
//         "as_at_date": "2023-09-30",
//         "currency": "GBP",
//         "capital_assets": {
//             "accounts": [
//                 {
//                     "name": "Other Capital Asset Brought Forward",
//                     "nominal_code": "601-4",
//                     "total_debit_value": 800
//                 },
//                 {
//                     "name": "Other Capital Asset Purchase",
//                     "nominal_code": "602-4",
//                     "total_debit_value": 1649
//                 },
//                 {
//                     "name": "Other Capital Asset Depreciation Brought Forward",
//                     "nominal_code": "605-4",
//                     "total_debit_value": -533
//                 },
//                 {
//                     "name": "Other Capital Asset Depreciation",
//                     "nominal_code": "606-4",
//                     "total_debit_value": -816
//                 }
//             ],
//             "net_book_value": 1099
//         },
//         "current_assets": {
//             "accounts": [
//                 {
//                     "name": "Trade Debtors",
//                     "nominal_code": "681",
//                     "total_debit_value": 2040
//                 },
//                 {
//                     "name": "Bank Account: Default bank account",
//                     "nominal_code": "750-1",
//                     "total_debit_value": 21722
//                 },
//                 {
//                     "name": "VAT Reclaimed",
//                     "nominal_code": "818",
//                     "total_debit_value": 78
//                 }
//             ]
//         },
//         "current_liabilities": {
//             "accounts": [
//                 {
//                     "name": "Trade Creditors",
//                     "nominal_code": "796",
//                     "total_debit_value": -865
//                 },
//                 {
//                     "name": "VAT",
//                     "nominal_code": "817",
//                     "total_debit_value": -5083
//                 },
//                 {
//                     "name": "Corporation Tax",
//                     "nominal_code": "820",
//                     "total_debit_value": -4932
//                 },
//                 {
//                     "name": "Expense Account: Development Team",
//                     "nominal_code": "905-1",
//                     "total_debit_value": -2055
//                 },
//                 {
//                     "name": "Suspense Account",
//                     "nominal_code": "999",
//                     "total_debit_value": -100
//                 }
//             ]
//         },
//         "net_current_assets": 10806,
//         "total_assets": 11905,
//         "owners_equity": {
//             "accounts": [
//                 {
//                     "name": "Share Premium",
//                     "nominal_code": "670",
//                     "total_debit_value": -30
//                 }
//             ],
//             "retained_profit": -11875
//         },
//         "total_owners_equity": -11905
//     }
// }

// BalanceSheetAccount is an account and its signed debit total.
type BalanceSheetAccount struct {
	Name            string      `json:"name"`
	NominalCode     string      `json:"nominal_code"`
	TotalDebitValue json.Number `json:"total_debit_value"`
}

// BalanceSheet contains assets, liabilities, and owners' equity as of a date.
// Monetary amounts use json.Number to preserve decimal precision.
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

// GetBalanceSheetInput specifies an optional as-at date in YYYY-MM-DD format.
// Leave AsAtDate empty to use FreeAgent's default.
type GetBalanceSheetInput struct {
	AsAtDate string
}

// GetBalanceSheet fetches a single balance sheet, including account balances
// and totals.
func (c *Client) GetBalanceSheet(opts GetBalanceSheetInput) (BalanceSheet, error) {
	if opts.AsAtDate != "" {
		if _, err := time.Parse(time.DateOnly, opts.AsAtDate); err != nil {
			return BalanceSheet{}, fmt.Errorf("invalid as-at date %q: %w", opts.AsAtDate, err)
		}
	}
	endpoint := "/accounting/balance_sheet"

	query := url.Values{}
	if opts.AsAtDate != "" {
		query.Set("as_at_date", opts.AsAtDate)
	}

	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var result struct {
		BalanceSheet BalanceSheet `json:"balance_sheet"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet summary: %w", err)
	}
	return result.BalanceSheet, nil
}

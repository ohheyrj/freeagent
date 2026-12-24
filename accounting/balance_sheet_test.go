package accounting

import (
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetBalanceSheet(t *testing.T) {
	const response = `{"balance_sheet":{
		"accounting_period_start_date":"2025-04-01", "as_at_date":"2025-09-30", "currency":"GBP",
		"capital_assets":{"accounts":[{"name":"Equipment","nominal_code":"601-4","total_debit_value":800}],"net_book_value":800},
		"current_assets":{"accounts":[{"name":"Bank","nominal_code":"750-1","total_debit_value":2040}]},
		"current_liabilities":{"accounts":[{"name":"Trade Creditors","nominal_code":"796","total_debit_value":-865.50}]},
		"net_current_assets":1174.50, "total_assets":1974.50,
		"owners_equity":{"accounts":[{"name":"Share Premium","nominal_code":"670","total_debit_value":-30}],"retained_profit":-1944.50},
		"total_owners_equity":-1974.50
	}}`
	for _, tc := range []struct {
		name, date, query string
	}{
		{name: "default"},
		{name: "as-at date", date: "2025-09-30", query: "?as_at_date=2025-09-30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testutil.MockSingleGET(t, "/accounting/balance_sheet"+tc.query, response)
			got, err := GetBalanceSheet(t.Context(), client, BalanceSheetOptions{AsAtDate: tc.date})
			if err != nil {
				t.Fatal(err)
			}
			if got.AccountingPeriodStartDate != "2025-04-01" || got.AsAtDate != "2025-09-30" || got.Currency != "GBP" {
				t.Errorf("unexpected period or currency: %+v", got)
			}
			if got.CapitalAssets.NetBookValue != "800" || got.NetCurrentAssets != "1174.50" || got.TotalAssets != "1974.50" ||
				got.OwnersEquity.RetainedProfit != "-1944.50" || got.TotalOwnersEquity != "-1974.50" {
				t.Errorf("unexpected totals: %+v", got)
			}
			for _, section := range []struct {
				got  []BalanceSheetAccount
				want BalanceSheetAccount
			}{
				{got.CapitalAssets.Accounts, BalanceSheetAccount{Name: "Equipment", NominalCode: "601-4", TotalDebitValue: "800"}},
				{got.CurrentAssets.Accounts, BalanceSheetAccount{Name: "Bank", NominalCode: "750-1", TotalDebitValue: "2040"}},
				{got.CurrentLiabilities.Accounts, BalanceSheetAccount{Name: "Trade Creditors", NominalCode: "796", TotalDebitValue: "-865.50"}},
				{got.OwnersEquity.Accounts, BalanceSheetAccount{Name: "Share Premium", NominalCode: "670", TotalDebitValue: "-30"}},
			} {
				if len(section.got) != 1 || section.got[0] != section.want {
					t.Errorf("accounts = %+v, want [%+v]", section.got, section.want)
				}
			}
		})
	}
}

func TestGetBalanceSheetRejectsInvalidDate(t *testing.T) {
	if _, err := GetBalanceSheet(t.Context(), testutil.NoRequests(t), BalanceSheetOptions{AsAtDate: "2025-02-30"}); err == nil {
		t.Fatal("expected an error for an invalid as-at date")
	}
}

func TestGetBalanceSheetRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/accounting/balance_sheet", "{")
	if _, err := GetBalanceSheet(t.Context(), client, BalanceSheetOptions{}); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestGetBalanceSheetOpeningBalances(t *testing.T) {
	const path = "/accounting/balance_sheet/opening_balances"
	c := testutil.MockSingleGET(t, path, `{"balance_sheet":{"currency":"GBP","current_assets":{"accounts":[{"nominal_code":"750-1","total_debit_value":100.50}]}}}`)
	got, err := GetBalanceSheetOpeningBalances(t.Context(), c)
	accounts := got.CurrentAssets.Accounts
	if err != nil || got.Currency != "GBP" || len(accounts) != 1 || accounts[0].NominalCode != "750-1" || accounts[0].TotalDebitValue != "100.50" {
		t.Errorf("opening balances: %+v, %v", got, err)
	}
	testutil.CheckGETErrors(t, GetBalanceSheetOpeningBalances, path, "balance_sheet")
}

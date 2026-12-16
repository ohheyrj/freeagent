package freeagent

import (
	"fmt"
	"io"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func mockSingleGET(t *testing.T, endpoint, response string) *Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d HTTP requests, want 1", calls)
		}
	})
	return &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != http.MethodGet || req.URL.String() != BaseURL+endpoint || req.Body != nil {
				t.Fatalf("request = %s %s, body present = %t; want GET %s with no body", req.Method, req.URL, req.Body != nil, endpoint)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
		}),
	}}
}

func noReportRequests(t *testing.T) *Client {
	t.Helper()
	return &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid options triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}
}

func TestGetProfitAndLossSummary(t *testing.T) {
	client := mockSingleGET(t, "/accounting/profit_and_loss/summary", `{
		"profit_and_loss_summary": {
			"from":"2025-04-01", "to":"2025-09-30", "income":"1000.00", "expenses":"1250.50",
			"operating_profit":"-250.50", "retained_profit":"-300.50",
			"retained_profit_brought_forward":"1000.00", "retained_profit_carried_forward":"699.50",
			"less":[{"title":"Dividends", "total":"50.00"}]
		}
	}`)
	got, err := client.GetProfitAndLossSummary()
	if err != nil {
		t.Fatal(err)
	}
	if got.From != "2025-04-01" || got.To != "2025-09-30" || got.Income != "1000.00" || got.Expenses != "1250.50" ||
		got.OperatingProfit != "-250.50" || got.RetainedProfit != "-300.50" ||
		got.RetainedProfitBroughtForward != "1000.00" || got.RetainedProfitCarriedForward != "699.50" {
		t.Errorf("unexpected summary: %+v", got)
	}
	if want := []ProfitAndLossLess{{Title: "Dividends", Total: "50.00"}}; !slices.Equal(got.Less, want) {
		t.Errorf("less = %+v, want %+v", got.Less, want)
	}
}

func TestGetTrialBalanceSummary(t *testing.T) {
	const response = `{"trial_balance_summary":[{
		"category":"https://api.freeagent.com/v2/categories/750-1", "nominal_code":"750-1",
		"display_nominal_code":"750", "name":"Bank Account", "total":"-125.50"
	}]}`
	want := []TrialBalanceSummaryItem{{
		Category: "https://api.freeagent.com/v2/categories/750-1", NominalCode: "750-1",
		DisplayNominalCode: "750", Name: "Bank Account", Total: "-125.50",
	}}
	for _, tc := range []struct {
		name  string
		opts  TrialBalanceSummaryOptions
		query string
	}{
		{name: "default", query: "?page=1&per_page=100"},
		{name: "end date only", opts: TrialBalanceSummaryOptions{ToDate: "2025-09-30"}, query: "?page=1&per_page=100&to_date=2025-09-30"},
		{name: "date range", opts: TrialBalanceSummaryOptions{FromDate: "2025-04-01", ToDate: "2025-09-30"}, query: "?from_date=2025-04-01&page=1&per_page=100&to_date=2025-09-30"},
		{name: "same day", opts: TrialBalanceSummaryOptions{FromDate: "2025-09-30", ToDate: "2025-09-30"}, query: "?from_date=2025-09-30&page=1&per_page=100&to_date=2025-09-30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := mockSingleGET(t, "/accounting/trial_balance/summary"+tc.query, response)
			got, err := client.GetTrialBalanceSummary(tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("rows = %+v, want %+v", got, want)
			}
		})
	}
}

func TestGetTrialBalanceSummaryPaginates(t *testing.T) {
	var rows []string
	for i := 1; i <= 100; i++ {
		rows = append(rows, fmt.Sprintf(`{"nominal_code":"%03d","total":"-1.25"}`, i))
	}
	pages := []string{
		`{"trial_balance_summary":[` + strings.Join(rows, ",") + `]}`,
		`{"trial_balance_summary":[{"nominal_code":"750","total":"125.00"}]}`,
	}
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			want := fmt.Sprintf("%s/accounting/trial_balance/summary?from_date=2025-04-01&page=%d&per_page=100&to_date=2025-09-30", BaseURL, calls)
			if calls > len(pages) || req.Method != http.MethodGet || req.URL.String() != want {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Total-Count": {"101"}},
				Body:       io.NopCloser(strings.NewReader(pages[calls-1])),
			}, nil
		}),
	}}
	got, err := client.GetTrialBalanceSummary(TrialBalanceSummaryOptions{FromDate: "2025-04-01", ToDate: "2025-09-30"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 101 || got[0].NominalCode != "001" || got[100].NominalCode != "750" {
		t.Fatalf("unexpected trial balance: %+v", got)
	}
	var balance big.Rat
	for _, row := range got {
		total, ok := new(big.Rat).SetString(row.Total)
		if !ok {
			t.Fatalf("invalid total %q", row.Total)
		}
		balance.Add(&balance, total)
	}
	if balance.Sign() != 0 {
		t.Errorf("trial balance does not reconcile: %s", &balance)
	}
}

func TestGetTrialBalanceSummaryRejectsInvalidDates(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts TrialBalanceSummaryOptions
	}{
		{name: "invalid end date", opts: TrialBalanceSummaryOptions{ToDate: "2025-02-30"}},
		{name: "invalid start date", opts: TrialBalanceSummaryOptions{FromDate: "01-04-2025", ToDate: "2025-09-30"}},
		{name: "start without end", opts: TrialBalanceSummaryOptions{FromDate: "2025-04-01"}},
		{name: "reversed range", opts: TrialBalanceSummaryOptions{FromDate: "2025-09-30", ToDate: "2025-04-01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := noReportRequests(t).GetTrialBalanceSummary(tc.opts); err == nil || got != nil {
				t.Errorf("got (%+v, %v), want nil rows and an error", got, err)
			}
		})
	}
}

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
			client := mockSingleGET(t, "/accounting/balance_sheet"+tc.query, response)
			got, err := client.GetBalanceSheet(GetBalanceSheetInput{AsAtDate: tc.date})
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
	if _, err := noReportRequests(t).GetBalanceSheet(GetBalanceSheetInput{AsAtDate: "2025-02-30"}); err == nil {
		t.Fatal("expected an error for an invalid as-at date")
	}
}

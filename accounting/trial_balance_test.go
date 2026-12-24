package accounting

import (
	"fmt"
	"io"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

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
			client := testutil.MockSingleGET(t, "/accounting/trial_balance/summary"+tc.query, response)
			got, err := GetTrialBalanceSummary(t.Context(), client, tc.opts)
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
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			want := fmt.Sprintf("%s/accounting/trial_balance/summary?from_date=2025-04-01&page=%d&per_page=100&to_date=2025-09-30", freeagent.DefaultBaseURL, calls)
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
	got, err := GetTrialBalanceSummary(t.Context(), client, TrialBalanceSummaryOptions{FromDate: "2025-04-01", ToDate: "2025-09-30"})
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
			if got, err := GetTrialBalanceSummary(t.Context(), testutil.NoRequests(t), tc.opts); err == nil || got != nil {
				t.Errorf("got (%+v, %v), want nil rows and an error", got, err)
			}
		})
	}
}

func TestGetTrialBalanceSummaryRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/accounting/trial_balance/summary?page=1&per_page=100", "{")
	if _, err := GetTrialBalanceSummary(t.Context(), client, TrialBalanceSummaryOptions{}); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestGetTrialBalanceOpeningBalances(t *testing.T) {
	const path = "/accounting/trial_balance/summary/opening_balances"
	pages := []string{
		`{"trial_balance_summary":[` + strings.Repeat(`{"total":"1.00"},`, 99) + `{"total":"1.00"}]}`,
		`{"trial_balance_summary":[{"nominal_code":"750-1","bank_account":"/bank_accounts/10","total":"-100.00"}]}`,
	}
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s%s?page=%d&per_page=100", freeagent.DefaultBaseURL, path, calls)
		if calls > len(pages) || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(pages[calls-1]))}, nil
	})}}
	got, err := GetTrialBalanceOpeningBalances(t.Context(), c)
	if err != nil || len(got) != 101 || got[0].Total != "1.00" || got[100].BankAccount != "/bank_accounts/10" || got[100].Total != "-100.00" {
		t.Fatalf("opening trial balance: %d rows, %v", len(got), err)
	}
	testutil.CheckGETErrors(t, GetTrialBalanceOpeningBalances, path+"?page=1&per_page=100", "trial_balance_summary")
}

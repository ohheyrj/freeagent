package bank

import (
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetTransaction(t *testing.T) {
	const fixture = `{
	  "bank_transaction": {
	    "url": "https://api.freeagent.com/v2/bank_transactions/42",
	    "dated_on": "2026-12-10",
	    "amount": "-10.80",
	    "unexplained_amount": "-5.00",
	    "bank_transaction_explanations": [{
	      "url": "https://api.freeagent.com/v2/bank_transaction_explanations/31",
	      "marked_for_review": true
	    }]
	  }
	}`

	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := freeagent.DefaultBaseURL + "/bank_transactions/42"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			if got := req.Header.Get("X-Api-Version"); got != "2026-09-01" {
				t.Errorf("X-Api-Version = %q, want 2026-09-01", got)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(fixture)),
			}, nil
		}),
	}}

	got, err := GetTransaction(t.Context(), client, "42")
	if err != nil {
		t.Fatal(err)
	}
	want := Transaction{
		URL:               "https://api.freeagent.com/v2/bank_transactions/42",
		DatedOn:           "2026-12-10",
		Amount:            "-10.80",
		UnexplainedAmount: "-5.00",
		Explanations: []TransactionExplanation{{
			URL:             "https://api.freeagent.com/v2/bank_transaction_explanations/31",
			MarkedForReview: true,
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("bank transaction = %+v, want %+v", got, want)
	}

	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestListTransactions(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	for _, view := range []string{"", "all", "unexplained", "explained", "manual", "imported", "marked_for_review"} {
		t.Run(view, func(t *testing.T) {
			opts := ListTransactionsOptions{AccountID: "17", View: view}
			q := url.Values{"bank_account": {base + "/bank_accounts/17"}, "per_page": {"100"}}
			if view != "" {
				opts.FromDate, opts.ToDate = "2026-01-01", "2026-01-31"
				q.Set("view", view)
				q.Set("from_date", opts.FromDate)
				q.Set("to_date", opts.ToDate)
			}
			calls := 0
			transport := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				q.Set("page", strconv.Itoa(calls))
				if calls > 2 || r.Method != "GET" || r.URL.String() != base+"/bank_transactions?"+q.Encode() || r.Header.Get("X-Api-Version") != "2026-09-01" {
					t.Fatalf("unexpected page %d request: %s %s, version %q", calls, r.Method, r.URL, r.Header.Get("X-Api-Version"))
				}
				body := `{"bank_transactions":[{"description":"page ` + strconv.Itoa(calls) + `"}]}`
				return &http.Response{StatusCode: 200, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			c, err := freeagent.NewClient(freeagent.Config{BaseURL: base, AccessToken: "access", HTTPClient: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := ListTransactions(t.Context(), c, opts)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(got) != 2 || got[0].Description != "page 1" || got[1].Description != "page 2" {
				t.Fatalf("unexpected result after %d requests: %+v", calls, got)
			}
		})
	}
}

func TestInvalidTransactionInputs(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, opts := range []ListTransactionsOptions{{}, {AccountID: "17", View: "invalid"}} {
		if _, err := ListTransactions(t.Context(), c, opts); err == nil {
			t.Errorf("accepted invalid options: %+v", opts)
		}
	}
	if _, err := GetTransaction(t.Context(), c, "0"); err == nil {
		t.Error("accepted zero transaction ID")
	}
}

func TestTransactionReadErrors(t *testing.T) {
	c := testutil.MockSingleGET(t, "/bank_transactions/17", "{")
	if _, err := GetTransaction(t.Context(), c, "17"); err == nil {
		t.Error("accepted malformed transaction")
	}
	endpoint := "/bank_transaction_explanations?bank_account=" + url.QueryEscape(freeagent.DefaultBaseURL+"/bank_accounts/17") + "&page=1&per_page=100"
	if got, err := FetchAttachmentMap(t.Context(), testutil.MockSingleGET(t, endpoint, "{"), "17"); err == nil || got != nil {
		t.Errorf("expected failed lookup, got %v, %v", got, err)
	}
}

func TestDeleteTransaction(t *testing.T) {
	testutil.CheckDelete(t, DeleteTransaction, "bank transaction ID", "42", "/bank_transaction/42")
}

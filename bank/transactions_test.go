package bank

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent"
)

type transactionTransport func(*http.Request) (*http.Response, error)

func (f transactionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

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
		Transport: transactionTransport(func(req *http.Request) (*http.Response, error) {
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

	got, err := GetTransaction(client, "42")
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

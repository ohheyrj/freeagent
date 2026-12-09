package bankaccounts

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent/freeagent"
)

type explanationsTransport func(*http.Request) (*http.Response, error)

func (f explanationsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestExplanationsCommand(t *testing.T) {
	const fixture = `{"bank_transaction_explanations":[{
		"url":"https://api.freeagent.com/v2/bank_transaction_explanations/31",
		"bank_transaction":"https://api.freeagent.com/v2/bank_transactions/23",
		"category":"https://api.freeagent.com/v2/categories/602-1",
		"attachments":[{"url":"https://api.freeagent.com/v2/attachments/8"}]
	}]}`
	for _, format := range []string{"table", "json"} {
		t.Run(format, func(t *testing.T) {
			calls := 0
			client := &freeagent.Client{HTTPClient: &http.Client{Transport: explanationsTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				endpoint, _, _ := strings.Cut(req.URL.String(), "?")
				if req.Method != http.MethodGet || endpoint != freeagent.BaseURL+"/bank_transaction_explanations" {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL)
				}
				if got := req.URL.Query().Get("bank_account"); got != freeagent.BaseURL+"/bank_accounts/17" {
					t.Errorf("unexpected bank_account: %q", got)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixture))}, nil
			})}}
			cmd := newExplanationsCommand(func() (*freeagent.Client, error) { return client, nil })
			var out bytes.Buffer
			cmd.SetOut(&out)
			args := []string{"--account=17"}
			if format == "json" {
				args = append(args, "--json")
			}
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("made %d requests, want 1", calls)
			}
			if format == "json" {
				var got []freeagent.BankTransactionExplanation
				if err := json.Unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 || got[0].URL != "https://api.freeagent.com/v2/bank_transaction_explanations/31" ||
					got[0].BankTransactionURL != "https://api.freeagent.com/v2/bank_transactions/23" ||
					got[0].CategoryURL != "https://api.freeagent.com/v2/categories/602-1" ||
					len(got[0].Attachments) != 1 || got[0].Attachments[0].URL != "https://api.freeagent.com/v2/attachments/8" {
					t.Errorf("unexpected JSON: %s", out.String())
				}
				return
			}
			for _, want := range []string{"31", "23", "602-1", "Yes"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("table missing %q: %s", want, out.String())
				}
			}
		})
	}
}

func TestExplanationsCommandRequiresAccount(t *testing.T) {
	cmd := newExplanationsCommand(func() (*freeagent.Client, error) {
		t.Fatal("created a client without a bank account ID")
		return nil, nil
	})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--account is required") {
		t.Fatalf("error = %v, want missing account error", err)
	}
}

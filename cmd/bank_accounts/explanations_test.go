package bankaccounts

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent/freeagent"
)

type explanationsTransport func(*http.Request) (*http.Response, error)

func (f explanationsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestExplanationsCommand(t *testing.T) {
	const description = "Monthly software subscription renewal for the reporting dashboard"
	const fixture = `{"bank_transaction_explanations":[{
		"url":"https://api.freeagent.com/v2/bank_transaction_explanations/31",
		"bank_transaction":"https://api.freeagent.com/v2/bank_transactions/23",
		"category":"https://api.freeagent.com/v2/categories/602-1",
		"marked_for_review":true,
		"dated_on":"2026-12-10",
		"description":"` + description + `",
		"gross_value":"-10.80",
		"attachments":[{"url":"https://api.freeagent.com/v2/attachments/8"}]
	}]}`
	for _, tt := range []struct {
		name           string
		asJSON         bool
		categoryStatus int
		categoryBody   string
		wantCategory   string
	}{
		{
			name:           "table with category name",
			categoryStatus: http.StatusOK,
			categoryBody:   `{"general_categories":[{"url":"https://api.freeagent.com/v2/categories/602-1","description":"Office Equipment"}]}`,
			wantCategory:   "Office Equipment (602-1)",
		},
		{
			name:           "table with unknown category",
			categoryStatus: http.StatusOK,
			categoryBody:   `{"general_categories":[{"url":"https://api.freeagent.com/v2/categories/602","description":"Office Equipment"}]}`,
			wantCategory:   "602-1",
		},
		{
			name:           "table with failed category lookup",
			categoryStatus: http.StatusForbidden,
			wantCategory:   "602-1",
		},
		{name: "json", asJSON: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := &freeagent.Client{HTTPClient: &http.Client{Transport: explanationsTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls == 2 && !tt.asJSON && req.Method == http.MethodGet && req.URL.String() == freeagent.BaseURL+"/categories" {
					return &http.Response{StatusCode: tt.categoryStatus, Body: io.NopCloser(strings.NewReader(tt.categoryBody))}, nil
				}
				endpoint, _, _ := strings.Cut(req.URL.String(), "?")
				if calls != 1 || req.Method != http.MethodGet || endpoint != freeagent.BaseURL+"/bank_transaction_explanations" {
					t.Fatalf("unexpected request %d: %s %s", calls, req.Method, req.URL)
				}
				if got := req.URL.Query().Get("bank_account"); got != freeagent.BaseURL+"/bank_accounts/17" {
					t.Errorf("unexpected bank_account: %q", got)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixture))}, nil
			})}}
			cmd := newExplanationsCommand(func() (*freeagent.Client, error) { return client, nil })
			var out, stderr bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&stderr)
			args := []string{"--account=17"}
			wantCalls := 2
			if tt.asJSON {
				args = append(args, "--json")
				wantCalls = 1
			}
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if calls != wantCalls {
				t.Errorf("made %d requests, want %d", calls, wantCalls)
			}
			if tt.categoryStatus == http.StatusForbidden {
				if !strings.Contains(stderr.String(), "Could not load category names; showing codes") {
					t.Errorf("missing category lookup warning: %q", stderr.String())
				}
			} else if stderr.Len() != 0 {
				t.Errorf("unexpected stderr: %q", stderr.String())
			}
			if tt.asJSON {
				var got []freeagent.BankTransactionExplanation
				if err := json.Unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 || got[0].URL != "https://api.freeagent.com/v2/bank_transaction_explanations/31" ||
					got[0].BankTransactionURL != "https://api.freeagent.com/v2/bank_transactions/23" ||
					got[0].CategoryURL != "https://api.freeagent.com/v2/categories/602-1" || !got[0].MarkedForReview ||
					got[0].DatedOn != "2026-12-10" || got[0].Description != description || got[0].GrossValue != "-10.80" ||
					len(got[0].Attachments) != 1 || got[0].Attachments[0].URL != "https://api.freeagent.com/v2/attachments/8" {
					t.Errorf("unexpected JSON: %s", out.String())
				}
				return
			}
			var tableRows [][]string
			for _, line := range strings.Split(out.String(), "\n") {
				inner, ok := strings.CutPrefix(line, "│")
				if !ok {
					continue
				}
				cells := strings.Split(strings.TrimSuffix(inner, "│"), "│")
				for i := range cells {
					cells[i] = strings.TrimSpace(cells[i])
				}
				tableRows = append(tableRows, cells)
			}
			wantHeader := []string{"DATE", "DESCRIPTION", "AMOUNT", "CATEGORY CODE", "NEEDS REVIEW", "ATTACHMENT", "EXPLANATION ID", "TRANSACTION ID"}
			if len(tableRows) != 3 || !slices.Equal(tableRows[0], wantHeader) || len(tableRows[1]) != 8 || len(tableRows[2]) != 8 {
				t.Fatalf("want headers and a two-line explanation row: %s", out.String())
			}
			first, second := tableRows[1], tableRows[2]
			if second[1] == "" || first[1]+" "+second[1] != description {
				t.Errorf("wrapped description = %q / %q, want %q", first[1], second[1], description)
			}
			if want := []string{"2026-12-10", first[1], "-10.80", tt.wantCategory, "Yes", "Yes", "31", "23"}; !slices.Equal(first, want) {
				t.Errorf("table row = %q, want %q", first, want)
			}
			if want := []string{"", second[1], "", "", "", "", "", ""}; !slices.Equal(second, want) {
				t.Errorf("continuation row = %q, want %q", second, want)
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

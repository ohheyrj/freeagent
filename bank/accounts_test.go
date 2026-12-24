package bank

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListAccounts(t *testing.T) {
	for _, view := range []string{"", "standard_bank_accounts", "credit_card_accounts", "paypal_accounts"} {
		t.Run(view, func(t *testing.T) {
			client := &freeagent.Client{HTTPClient: &http.Client{
				Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
					q := req.URL.Query()
					if req.Method != http.MethodGet || !strings.HasSuffix(req.URL.Path, "/bank_accounts") || q.Get("view") != view || q.Has("view") != (view != "") {
						t.Errorf("unexpected request: %s %s for view %q", req.Method, req.URL, view)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"bank_accounts":[{"name":"Business","current_balance":"42.00"}]}`)),
					}, nil
				}),
			}}
			got, err := ListAccounts(t.Context(), client, view)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Name != "Business" || got[0].CurrentBalance != "42.00" {
				t.Errorf("unexpected accounts: %+v", got)
			}
		})
	}
}

func TestListAccountsRejectsInvalidView(t *testing.T) {
	if _, err := ListAccounts(t.Context(), &freeagent.Client{}, "invalid"); err == nil {
		t.Fatal("expected an error for invalid view")
	}
}

func TestDeleteAccount(t *testing.T) {
	testutil.CheckDelete(t, DeleteAccount, "bank account ID", "42", "/bank_accounts/42")
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/bank_accounts/42", `{"bank_account":{"name":"Main","latest_activity_date":"2026-01-02","bank_guess_enabled":true,"secondary_sort_code":"001122","email":"bank@example.org"}}`)
	got, err := Get(t.Context(), c, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Main" || !got.BankGuessEnabled || got.LatestActivityDate != "2026-01-02" || got.SecondarySortCode != "001122" || got.Email != "bank@example.org" {
		t.Errorf("unexpected bank_account: %+v", got)
	}
	if _, err := Get(t.Context(), testutil.NoRequests(t), "0"); err == nil {
		t.Error("accepted zero ID")
	}
	testutil.CheckGETByIDErrors(t, Get, "/bank_accounts", "bank_account")
}

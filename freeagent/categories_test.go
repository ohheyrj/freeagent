package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestListCategories(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/categories"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"income_categories": [{"description": "Sales", "nominal_code": "001"}],
					"admin_expenses_categories": [{"description": "Business Entertaining", "nominal_code": "220", "allowable_for_tax": false}]
				}`)),
			}, nil
		}),
	}}

	got, err := client.ListCategories(ListCategoriesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	if len(got.Income) != 1 || got.Income[0].NominalCode != "001" || got.Income[0].AllowableForTax != nil {
		t.Errorf("income = %+v, want one category with code 001 and no tax flag", got.Income)
	}
	if len(got.AdminExpenses) != 1 {
		t.Fatalf("got %d admin expenses, want 1", len(got.AdminExpenses))
	}
	if flag := got.AdminExpenses[0].AllowableForTax; flag == nil || *flag {
		t.Error("admin expense tax flag should be explicitly false")
	}
}

func TestListCategoriesWithSubAccounts(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if got := req.URL.Query().Get("sub_accounts"); got != "true" {
				t.Errorf("sub_accounts = %q, want true", got)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{}`)),
			}, nil
		}),
	}}

	if _, err := client.ListCategories(ListCategoriesOptions{IncludeSubAccounts: true}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

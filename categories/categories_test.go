package categories

import (
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories", `{
		"income_categories": [{"description":"Sales","nominal_code":"001"}],
		"admin_expenses_categories": [{"description":"Business Entertaining","nominal_code":"220","allowable_for_tax":false}],
		"cost_of_sales_categories": [{"description":"Materials","allowable_for_tax":true}],
		"general_categories": [{"description":"Bank Account"}]
	}`)
	got, err := List(t.Context(), client, ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Income) != 1 || got.Income[0].NominalCode != "001" || got.Income[0].AllowableForTax != nil {
		t.Errorf("income = %+v, want one category with code 001 and no tax flag", got.Income)
	}
	if len(got.AdminExpenses) != 1 || got.AdminExpenses[0].AllowableForTax == nil || *got.AdminExpenses[0].AllowableForTax {
		t.Errorf("admin expenses = %+v, want one category with an explicit false tax flag", got.AdminExpenses)
	}
	if len(got.CostOfSales) != 1 || got.CostOfSales[0].AllowableForTax == nil || !*got.CostOfSales[0].AllowableForTax {
		t.Errorf("cost of sales = %+v, want one category with a true tax flag", got.CostOfSales)
	}
	if len(got.General) != 1 || got.General[0].Description != "Bank Account" {
		t.Errorf("general = %+v, want one bank account", got.General)
	}
}

func TestListWithSubAccounts(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories?sub_accounts=true", `{"general_categories":[{"nominal_code":"750-1"}]}`)
	got, err := List(t.Context(), client, ListOptions{IncludeSubAccounts: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.General) != 1 || got.General[0].NominalCode != "750-1" {
		t.Errorf("general = %+v, want subaccount 750-1", got.General)
	}
}

func TestListRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories", "{")
	if _, err := List(t.Context(), client, ListOptions{}); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestListRequiresCategoryGroup(t *testing.T) {
	for _, body := range []string{"", `{}`, `{"income_categories":null}`} {
		if _, err := List(t.Context(), testutil.MockSingleGET(t, "/categories", body), ListOptions{}); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	got, err := List(t.Context(), testutil.MockSingleGET(t, "/categories", `{"income_categories":[]}`), ListOptions{})
	if err != nil || got.Income == nil {
		t.Errorf("empty group: got %v, %v", got, err)
	}
}

func TestDelete(t *testing.T) {
	for _, code := range []string{"001", "750-1"} {
		testutil.CheckDelete(t, Delete, "nominal code", code, "/categories/"+code)
	}
	for _, code := range []string{"1-", "1-2-3", "abc"} {
		if err := Delete(t.Context(), testutil.NoRequests(t), code); err == nil {
			t.Errorf("accepted nominal code %q", code)
		}
	}
}

package company

import (
	"reflect"
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetInfo(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company", `{"company":{
		"url":"https://api.freeagent.com/v2/company", "id":"12345", "name":"Example Ltd", "subdomain":"example",
		"type":"UkLimitedCompany", "currency":"GBP", "mileage_units":"miles",
		"company_start_date":"2020-05-01", "freeagent_start_date":"2021-05-01", "first_accounting_year_end":"2021-04-30",
		"annual_accounting_periods":[{"starts_on":"2020-05-01","ends_on":"2021-04-30"},{"starts_on":"2021-05-01","ends_on":"2022-04-30"}],
		"company_registration_number":"00012345", "sales_tax_registration_status":"Registered", "sales_tax_registration_number":"123456",
		"cis_enabled":true, "cis_subcontractor":true, "cis_contractor":true
	}}`)
	want := Info{
		URL: "https://api.freeagent.com/v2/company", ID: "12345", Name: "Example Ltd", Subdomain: "example",
		Type: "UkLimitedCompany", Currency: "GBP", MileageUnits: "miles",
		CompanyStartDate: "2020-05-01", FreeagentStartDate: "2021-05-01", FirstAccountingYearEnd: "2021-04-30",
		AnnualAccountingPeriods: []AccountingPeriod{
			{StartsOn: "2020-05-01", EndsOn: "2021-04-30"},
			{StartsOn: "2021-05-01", EndsOn: "2022-04-30"},
		},
		CompanyRegistrationNumber: "00012345", SalesTaxRegistrationStatus: "Registered", SalesTaxRegistrationNumber: "123456",
		CisEnabled: true, CisSubcontractor: true, CisContractor: true,
	}
	got, err := GetInfo(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("company = %+v, want %+v", got, want)
	}
}

func TestListBusinessCategories(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company/business_categories", `{"business_categories":["Accounting & Bookkeeping","Software Development"]}`)
	got, err := ListBusinessCategories(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Accounting & Bookkeeping", "Software Development"}; !slices.Equal(got, want) {
		t.Errorf("categories = %q, want %q", got, want)
	}
}

func TestGetTaxTimeline(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company/tax_timeline", `{"timeline_items":[
		{"description":"VAT return", "nature":"Submission and Payment Due", "dated_on":"2025-11-07", "amount_due":"-214.16", "is_personal":false},
		{"description":"Corporation Tax", "amount_due":3543.70},
		{"description":"Self Assessment", "amount_due":0, "is_personal":true},
		{"description":"Accounts filing"},
		{"description":"Tax deadline", "amount_due":null}
	]}`)
	got, err := GetTaxTimeline(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("got %d timeline items, want 5", len(got))
	}
	if got[0].Description != "VAT return" || got[0].Nature != "Submission and Payment Due" || got[0].DatedOn != "2025-11-07" || got[0].IsPersonal || !got[2].IsPersonal {
		t.Errorf("unexpected timeline details: %+v", got)
	}
	for i, want := range []string{"-214.16", "3543.70", "0"} {
		if amount := got[i].AmountDue; amount == nil || amount.String() != want {
			t.Errorf("item %q: amount = %v, want %q", got[i].Description, amount, want)
		}
	}
	for _, item := range got[3:] {
		if item.AmountDue != nil {
			t.Errorf("item %q: amount = %v, want nil", item.Description, item.AmountDue)
		}
	}
}

func TestGetInfoNumericID(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company", `{"company":{"id":9007199254740993,"name":"Example Ltd","company_registration_number":"00012345"}}`)
	got, err := GetInfo(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "9007199254740993" || got.Name != "Example Ltd" || got.CompanyRegistrationNumber != "00012345" {
		t.Errorf("unexpected company: %+v", got)
	}
}

func TestGetInfoRejectsInvalidID(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company", `{"company":{"id":"not-a-number"}}`)
	if _, err := GetInfo(t.Context(), client); err == nil {
		t.Fatal("expected an error for a non-numeric company ID")
	}
}

func TestListBusinessCategoriesRejectsInvalidResponse(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company/business_categories", `{"business_categories":false}`)
	if _, err := ListBusinessCategories(t.Context(), client); err == nil {
		t.Fatal("expected an error for a non-array business category list")
	}
}

func TestGetTaxTimelineRejectsInvalidAmount(t *testing.T) {
	client := testutil.MockSingleGET(t, "/company/tax_timeline", `{"timeline_items":[{"amount_due":"unknown"}]}`)
	if _, err := GetTaxTimeline(t.Context(), client); err == nil {
		t.Fatal("expected an error for a non-numeric amount due")
	}
}

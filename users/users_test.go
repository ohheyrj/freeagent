package users

import (
	"maps"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const userFixture = `{"url":"https://api.freeagent.com/v2/users/119","first_name":"Sam","last_name":"Lee"}`

func TestList(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users?page=1&per_page=100", `{"users":[`+userFixture+`]}`)
	got, err := List(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := User{URL: "https://api.freeagent.com/v2/users/119", FirstName: "Sam", LastName: "Lee"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("unexpected users: %+v", got)
	}
}

func TestFetchNames(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users?page=1&per_page=100", `{"users":[`+userFixture+`,{"url":"/users/120","first_name":"Alex","last_name":"Chen"}]}`)
	got, err := FetchNames(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"https://api.freeagent.com/v2/users/119": "Sam Lee", "/users/120": "Alex Chen"}
	if !maps.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestGetCurrent(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users/me", `{"user":`+userFixture+`}`)
	got, err := GetCurrent(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := User{URL: "https://api.freeagent.com/v2/users/119", FirstName: "Sam", LastName: "Lee"}
	if got != want {
		t.Errorf("user = %+v, want %+v", got, want)
	}
}

func TestCurrentID(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users/me", `{"user":`+userFixture+`}`)
	if id, err := CurrentID(t.Context(), client); err != nil || id != "119" {
		t.Fatalf("CurrentID = %q, %v", id, err)
	}
}

func TestUserID(t *testing.T) {
	user := User{URL: "https://api.freeagent.com/v2/users/119/?source=profile#details"}
	if id, err := user.ID(); err != nil || id != "119" {
		t.Fatalf("ID = %q, %v", id, err)
	}
	for _, raw := range []string{"", "/users/", "/users/0", "/users/-1", "/users/me", "/users/%zz", "/users/18446744073709551616"} {
		if id, err := (User{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func TestMalformedResponses(t *testing.T) {
	if _, err := CurrentID(t.Context(), testutil.MockSingleGET(t, "/users/me", "{")); err == nil {
		t.Error("CurrentID accepted malformed JSON")
	}
	if _, err := FetchNames(t.Context(), testutil.MockSingleGET(t, "/users?page=1&per_page=100", "{")); err == nil {
		t.Error("FetchNames accepted malformed JSON")
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "user ID", "42", "/users/42")
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/users/42", `{"user":{"first_name":"Sam","permission_level":8,"unique_tax_reference":"0123456789","opening_mileage":12.50,"current_payroll_profile":{"total_pay_in_previous_employment":"123.40","total_tax_in_previous_employment":15.30}}}`)
	got, err := Get(t.Context(), c, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.FirstName != "Sam" || got.PermissionLevel != 8 || got.UniqueTaxReference != "0123456789" || got.OpeningMileage != "12.50" || got.CurrentPayrollProfile == nil || got.CurrentPayrollProfile.TotalPayInPreviousEmployment != "123.40" || got.CurrentPayrollProfile.TotalTaxInPreviousEmployment != "15.30" {
		t.Errorf("unexpected user: %+v", got)
	}
	if _, err := Get(t.Context(), testutil.NoRequests(t), "0"); err == nil {
		t.Error("accepted zero ID")
	}
	testutil.CheckGETByIDErrors(t, Get, "/users", "user")
}

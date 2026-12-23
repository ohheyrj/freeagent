package journalsets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const category = freeagent.DefaultBaseURL + "/categories/001"
const entryURL = freeagent.DefaultBaseURL + "/journal_sets/7/journal_entries/1"

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, "/journal_sets?page=1&per_page=100", `{"journal_sets":[]}`)
	if got, err := List(t.Context(), c, ListOptions{}); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestFilteredPages(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/journal_sets?from_date=2025-01-01&page=%d&per_page=100"+
			"&tag=A%%26B&to_date=2025-01-31&updated_since=2025-01-02T09%%3A00%%3A00%%2B01%%3A00", freeagent.DefaultBaseURL, calls)
		if calls > 2 || r.Method != "GET" || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"journal_sets":[{"description":"Set %d"}]}`, calls)
		return &http.Response{StatusCode: 200, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c, ListOptions{FromDate: "2025-01-01", ToDate: "2025-01-31", UpdatedSince: "2025-01-02T09:00:00+01:00", Tag: "A&B"})
	if err != nil || calls != 2 || len(got) != 2 || got[0].Description != "Set 1" || got[1].Description != "Set 2" {
		t.Fatalf("got %v, %v after %d requests", got, err, calls)
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/journal_sets/7", `{"journal_set":{
"dated_on":"2025-04-01","tag":"APP",
"journal_entries":[
{"category":"https://api.freeagent.com/v2/categories/001","debit_value":"-12.50"},
{"user":"/v2/users/2","debit_value":"12.50"}]}}`)
	got, err := Get(t.Context(), c, "7")
	if err != nil || got.Tag != "APP" || got.DatedOn != "2025-04-01" ||
		len(got.JournalEntries) != 2 ||
		got.JournalEntries[0].CategoryURL != category || got.JournalEntries[0].DebitValue != "-12.50" || got.JournalEntries[1].UserURL != "/v2/users/2" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestOpeningBalances(t *testing.T) {
	c := testutil.MockSingleGET(t, "/journal_sets/opening_balances", `{"journal_set":{
 "journal_entries":[{"url":"/v2/journal_sets/1/journal_entries/3","contact":"/v2/contacts/2","debit_value":"15.00"}],
 "bank_accounts":[{"url":"/v2/bank_accounts/1","description":"Current","debit_value":"-10.00"}],
 "stock_items":[{"url":"/v2/stock_items/2","debit_value":"-5.00"}]}}`)
	got, err := GetOpeningBalances(t.Context(), c)
	if err != nil || got.DatedOn != "" ||
		len(got.JournalEntries) != 1 || got.JournalEntries[0].ContactURL != "/v2/contacts/2" ||
		len(got.BankAccounts) != 1 || got.BankAccounts[0].Description != "Current" ||
		len(got.StockItems) != 1 || got.StockItems[0].DebitValue != "-5.00" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func writeClient(t *testing.T, method, path, body string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("got %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path || (r.Body == nil) != (body == "") {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		if r.Body != nil {
			defer r.Body.Close()
			var got, want map[string]any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(body), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %#v, want %#v", got, want)
			}
		}
		if method == "POST" {
			return &http.Response{StatusCode: 201, Header: http.Header{"Location": {freeagent.DefaultBaseURL + "/journal_sets/7"}}, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})}}
}

func validSet() CreateOptions {
	return CreateOptions{DatedOn: "2025-05-01", Description: "Correction", Tag: "APP", JournalEntries: []EntryOptions{
		{CategoryURL: category, DebitValue: "0.10"},
		{CategoryURL: category, DebitValue: "0.20"},
		{CategoryURL: freeagent.DefaultBaseURL + "/categories/901", UserURL: freeagent.DefaultBaseURL + "/users/1", DebitValue: "-0.30"},
	}}
}

func TestCreate(t *testing.T) {
	c := writeClient(t, "POST", "/journal_sets", `{"journal_set":{"dated_on":"2025-05-01","description":"Correction","tag":"APP","journal_entries":[
 {"category":"https://api.freeagent.com/v2/categories/001","debit_value":"0.10"},
 {"category":"https://api.freeagent.com/v2/categories/001","debit_value":"0.20"},
 {"category":"https://api.freeagent.com/v2/categories/901","user":"https://api.freeagent.com/v2/users/1","debit_value":"-0.30"}]}}`)
	got, err := Create(t.Context(), c, validSet())
	if err != nil || got.URL != freeagent.DefaultBaseURL+"/journal_sets/7" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestUpdate(t *testing.T) {
	c := writeClient(t, "PUT", "/journal_sets/7", `{"journal_set":{"tag":"","journal_entries":[
 {"url":"https://api.freeagent.com/v2/journal_sets/7/journal_entries/1","_destroy":true},
 {"url":"/v2/journal_sets/7/journal_entries/2","debit_value":"-20.0"},
 {"category":"https://api.freeagent.com/v2/categories/001","debit_value":"20.0"}]}}`)
	err := Update(t.Context(), c, "7", UpdateOptions{Tag: new(""), JournalEntries: []EntryOptions{
		{URL: entryURL, Destroy: true}, {URL: "/v2/journal_sets/7/journal_entries/2", DebitValue: "-20.0"}, {CategoryURL: category, DebitValue: "20.0"},
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	if err := Delete(t.Context(), writeClient(t, "DELETE", "/journal_sets/7", ""), "7"); err != nil {
		t.Fatal(err)
	}
}

func TestAPIErrors(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			r.Body.Close()
		}
		return &http.Response{StatusCode: 403, Body: http.NoBody}, nil
	})}}
	_, list := List(t.Context(), c, ListOptions{})
	_, get := Get(t.Context(), c, "7")
	_, opening := GetOpeningBalances(t.Context(), c)
	_, createErr := Create(t.Context(), c, validSet())
	update := Update(t.Context(), c, "7", UpdateOptions{Description: new("Correction")})
	del := Delete(t.Context(), c, "7")
	for op, err := range map[string]error{"list": list, "get": get, "opening": opening, "create": createErr, "update": update, "delete": del} {
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 403 {
			t.Errorf("%s: got %v", op, err)
		}
	}
}

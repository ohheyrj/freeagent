package contacts

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	const fixture = `{
		"contact": {
			"url": "https://api.freeagent.com/v2/contacts/23",
			"organisation_name": "Acme Ltd",
			"first_name": "Sam",
			"last_name": "Taylor"
		}
	}`

	client := testutil.MockSingleGET(t, "/contacts/23", fixture)
	got, err := Get(t.Context(), client, "23")
	if err != nil {
		t.Fatal(err)
	}
	want := Contact{
		URL:              "https://api.freeagent.com/v2/contacts/23",
		OrganisationName: "Acme Ltd",
		FirstName:        "Sam",
		LastName:         "Taylor",
	}
	if got != want {
		t.Errorf("contact = %+v, want %+v", got, want)
	}
}

func TestGetRejectsInvalidID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", freeagent.DefaultBaseURL + "/contacts/23"} {
		if _, err := Get(t.Context(), client, id); err == nil {
			t.Errorf("Get(%q) returned no error", id)
		}
	}
}

func TestListPaginates(t *testing.T) {
	pages := []struct {
		number string
		body   string
	}{
		{"1", `{"contacts":[{"organisation_name":"Acme Ltd"}]}`},
		{"2", `{"contacts":[{"organisation_name":"Northwind Ltd"}]}`},
	}

	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			if calls >= len(pages) {
				t.Fatalf("unexpected extra request: %s", req.URL)
			}
			page := pages[calls]
			calls++

			query := req.URL.Query()
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if req.Method != http.MethodGet || endpoint != freeagent.DefaultBaseURL+"/contacts" ||
				query.Get("view") != "all" || query.Get("page") != page.number {
				t.Errorf("request = %s %s, want GET /contacts with view=all and page=%s",
					req.Method, req.URL, page.number)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Total-Count": {"101"}},
				Body:       io.NopCloser(strings.NewReader(page.body)),
			}, nil
		}),
	}}

	got, err := List(t.Context(), client, ListOptions{View: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != 2 ||
		got[0].OrganisationName != "Acme Ltd" ||
		got[1].OrganisationName != "Northwind Ltd" {
		t.Fatalf("made %d requests and got %+v; want one contact from each of two pages", calls, got)
	}
}

func TestListDefaultView(t *testing.T) {
	client := testutil.MockSingleGET(t, "/contacts?page=1&per_page=100", `{"contacts":[]}`)
	got, err := List(t.Context(), client, ListOptions{})
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no contacts and no error", got, err)
	}
}

func TestListRejectsInvalidView(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{View: "unknown"}); err == nil {
		t.Fatal("expected an error for invalid view")
	}
}

func TestGetRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/contacts/23", "{")
	if _, err := Get(t.Context(), client, "23"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestContactID(t *testing.T) {
	for _, raw := range []string{"/contacts/23", "https://api.freeagent.com/v2/contacts/23/?source=list#details"} {
		if id, err := (Contact{URL: raw}).ID(); err != nil || id != "23" {
			t.Errorf("ID for %q = %q, %v; want 23 and no error", raw, id, err)
		}
	}
	for _, raw := range []string{"", "/contacts/", "/contacts/0", "/contacts/-1", "/contacts/abc", "/contacts/%zz", "/contacts/18446744073709551616"} {
		if id, err := (Contact{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "contact ID", "42", "/contacts/42")
}

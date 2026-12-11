package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetContact(t *testing.T) {
	const fixture = `{
		"contact": {
			"url": "https://api.freeagent.com/v2/contacts/23",
			"organisation_name": "Acme Ltd",
			"first_name": "Sam",
			"last_name": "Taylor"
		}
	}`

	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := BaseURL + "/contacts/23"
			if req.Method != http.MethodGet || req.URL.String() != wantURL {
				t.Fatalf("request = %s %s, want GET %s", req.Method, req.URL, wantURL)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(fixture)),
			}, nil
		}),
	}}

	got, err := client.GetContact("23")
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
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestGetContactRejectsInvalidID(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid contact ID triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}

	for _, id := range []string{"", "0", "-1", BaseURL + "/contacts/23"} {
		if _, err := client.GetContact(id); err == nil {
			t.Errorf("GetContact(%q) returned no error", id)
		}
	}
}

func TestListContactsPaginates(t *testing.T) {
	pages := []struct {
		number string
		body   string
	}{
		{"1", `{"contacts":[{"organisation_name":"Acme Ltd"}]}`},
		{"2", `{"contacts":[{"organisation_name":"Northwind Ltd"}]}`},
	}

	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			if calls >= len(pages) {
				t.Fatalf("unexpected extra request: %s", req.URL)
			}
			page := pages[calls]
			calls++

			query := req.URL.Query()
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if req.Method != http.MethodGet || endpoint != BaseURL+"/contacts" ||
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

	got, err := client.ListContacts(ListContactsOptions{View: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != 2 ||
		got[0].OrganisationName != "Acme Ltd" ||
		got[1].OrganisationName != "Northwind Ltd" {
		t.Fatalf("made %d requests and got %+v; want one contact from each of two pages", calls, got)
	}
}

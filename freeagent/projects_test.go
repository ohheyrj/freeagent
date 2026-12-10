package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetProject(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/projects/17"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"project": {
						"url": "https://api.freeagent.com/v2/projects/17",
						"name": "Consulting",
						"status": "Active",
						"contact": "https://api.freeagent.com/v2/contacts/23",
						"currency": "GBP"
					}
				}`)),
			}, nil
		}),
	}}

	got, err := client.GetProject("17")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	want := Project{
		URL:        "https://api.freeagent.com/v2/projects/17",
		Name:       "Consulting",
		Status:     "Active",
		ContactURL: "https://api.freeagent.com/v2/contacts/23",
		Currency:   "GBP",
	}
	if got != want {
		t.Errorf("project = %+v, want %+v", got, want)
	}
}

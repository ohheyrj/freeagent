package tasks

import (
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListByProject(t *testing.T) {
	endpoint := "/tasks?page=1&per_page=100&project=" + url.QueryEscape(freeagent.DefaultBaseURL+"/projects/17")
	client := testutil.MockSingleGET(t, endpoint, `{"tasks":[{"url":"/tasks/9","name":"Planning","status":"Active","project":"/projects/17"}]}`)
	got, err := List(t.Context(), client, "17")
	if err != nil {
		t.Fatal(err)
	}
	want := Task{URL: "/tasks/9", Name: "Planning", Status: "Active", ProjectURL: "/projects/17"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("tasks = %+v, want [%+v]", got, want)
	}
}

func TestListUsesConfiguredProjectURL(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("project") != base+"/projects/17" {
			t.Errorf("unexpected project filter: %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"tasks":[]}`))}, nil
	})}
	client, err := freeagent.NewClient(freeagent.Config{AccessToken: "access", BaseURL: base, HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := List(t.Context(), client, "17"); err != nil {
		t.Fatal(err)
	}
}

func TestListRejectsInvalidProjectID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"abc", "/projects/17", "1.5", "0", "-1", "+1"} {
		if _, err := List(t.Context(), client, id); err == nil {
			t.Errorf("accepted project ID %q", id)
		}
	}
}

func TestFetchNames(t *testing.T) {
	client := testutil.MockSingleGET(t, "/tasks?page=1&per_page=100", `{"tasks":[{"url":"/tasks/9","name":"Planning"},{"url":"/tasks/10","name":"Review"}]}`)
	got, err := FetchNames(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"/tasks/9": "Planning", "/tasks/10": "Review"}
	if !maps.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestFetchNamesRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/tasks?page=1&per_page=100", "{")
	if _, err := FetchNames(t.Context(), client); err == nil {
		t.Fatal("expected a decoding error")
	}
}

func TestTaskID(t *testing.T) {
	for _, raw := range []string{"/tasks/17", "https://api.freeagent.com/v2/tasks/17/?view=active#details"} {
		if id, err := (Task{URL: raw}).ID(); err != nil || id != "17" {
			t.Errorf("ID for %q = %q, %v; want 17 and no error", raw, id, err)
		}
	}
	for _, raw := range []string{"", "/tasks/", "/tasks/0", "/tasks/-1", "/tasks/abc", "/tasks/%zz", "/tasks/18446744073709551616"} {
		if id, err := (Task{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "task ID", "42", "/tasks/42")
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/tasks/42", `{"task":{"name":"Review","project":"/projects/7","status":"Active"}}`)
	got, err := Get(t.Context(), c, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Review" || got.ProjectURL != "/projects/7" || got.Status != "Active" {
		t.Errorf("unexpected task: %+v", got)
	}
	if _, err := Get(t.Context(), testutil.NoRequests(t), "0"); err == nil {
		t.Error("accepted zero ID")
	}
	testutil.CheckGETByIDErrors(t, Get, "/tasks", "task")
}

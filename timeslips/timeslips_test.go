package timeslips

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestTimeslipWrites(t *testing.T) {
	user, project, task, date := "1", "2", "3", "2026-12-01"
	empty, hours := "", "1.5"
	for _, tt := range []struct {
		name, method, path string
		fields             map[string]string
		write              func(*freeagent.Client) (Timeslip, error)
	}{
		{
			name: "create", method: http.MethodPost, path: "/timeslips",
			fields: map[string]string{
				"user": freeagent.DefaultBaseURL + "/users/1", "project": freeagent.DefaultBaseURL + "/projects/2",
				"task": freeagent.DefaultBaseURL + "/tasks/3", "dated_on": "2026-12-01", "hours": hours,
			},
			write: func(c *freeagent.Client) (Timeslip, error) {
				return Create(t.Context(), c, CreateOptions{
					UserID: "1", ProjectID: "2", TaskID: "3", DatedOn: "2026-12-01", Hours: hours,
				})
			},
		},
		{
			name: "update references and date", method: http.MethodPut, path: "/timeslips/4",
			fields: map[string]string{"user": freeagent.DefaultBaseURL + "/users/1", "project": freeagent.DefaultBaseURL + "/projects/2", "task": freeagent.DefaultBaseURL + "/tasks/3", "dated_on": date},
			write: func(c *freeagent.Client) (Timeslip, error) {
				return Update(t.Context(), c, "4", UpdateOptions{UserID: &user, ProjectID: &project, TaskID: &task, DatedOn: &date})
			},
		}, {
			name: "update leaves comment unchanged", method: http.MethodPut, path: "/timeslips/4",
			fields: map[string]string{"hours": hours},
			write: func(c *freeagent.Client) (Timeslip, error) {
				return Update(t.Context(), c, "4", UpdateOptions{Hours: &hours})
			},
		},
		{
			name: "update clears comment", method: http.MethodPut, path: "/timeslips/4",
			fields: map[string]string{"comment": ""},
			write: func(c *freeagent.Client) (Timeslip, error) {
				return Update(t.Context(), c, "4", UpdateOptions{Comment: &empty})
			},
		},
		{
			name: "delete", method: http.MethodDelete, path: "/timeslips/4",
			write: func(c *freeagent.Client) (Timeslip, error) {
				return Timeslip{}, Delete(t.Context(), c, "4")
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != tt.method || req.URL.String() != freeagent.DefaultBaseURL+tt.path {
					t.Errorf("request = %s %s, want %s %s", req.Method, req.URL, tt.method, freeagent.DefaultBaseURL+tt.path)
				}
				if tt.fields == nil {
					if req.Body != nil {
						req.Body.Close()
						t.Error("delete request should not have a body")
					}
					return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
				}
				if req.Body == nil {
					t.Fatal("write request is missing its body")
				}
				defer req.Body.Close()
				var payload map[string]map[string]string
				if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
					t.Fatalf("decode request: %v", err)
				}
				if len(payload) != 1 || !maps.Equal(payload["timeslip"], tt.fields) {
					t.Errorf("payload = %v, want timeslip fields %v", payload, tt.fields)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"timeslip":{"url":"/v2/timeslips/4","dated_on":"2026-12-01","hours":"1.5"}}`)),
				}, nil
			})}}

			got, err := tt.write(c)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("sent %d requests, want 1", calls)
			}
			if tt.fields != nil {
				want := Timeslip{URL: "/v2/timeslips/4", DatedOn: "2026-12-01", Hours: hours}
				if got != want {
					t.Errorf("timeslip = %+v, want %+v", got, want)
				}
			}
		})
	}
}

func TestList(t *testing.T) {
	q := url.Values{"view": {"unbilled"}, "user": {freeagent.DefaultBaseURL + "/users/1"}, "project": {freeagent.DefaultBaseURL + "/projects/2"}, "task": {freeagent.DefaultBaseURL + "/tasks/3"}, "from_date": {"2026-12-01"}, "to_date": {"2026-12-31"}, "page": {"1"}, "per_page": {"100"}}
	client := testutil.MockSingleGET(t, "/timeslips?"+q.Encode(), `{"timeslips":[{"hours":"1.5"}]}`)
	got, err := List(t.Context(), client, ListOptions{View: "unbilled", UserID: "1", ProjectID: "2", TaskID: "3", FromDate: "2026-12-01", ToDate: "2026-12-31"})
	if err != nil || len(got) != 1 || got[0].Hours != "1.5" {
		t.Fatalf("unexpected timeslips: %+v, %v", got, err)
	}
}

func TestListDefaultView(t *testing.T) {
	client := testutil.MockSingleGET(t, "/timeslips?page=1&per_page=100", `{"timeslips":[]}`)
	if _, err := List(t.Context(), client, ListOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidTimeslipInputs(t *testing.T) {
	c := testutil.NoRequests(t)
	if _, err := List(t.Context(), c, ListOptions{View: "invalid"}); err == nil {
		t.Error("accepted invalid view")
	}
	hours := "1"
	for _, id := range []string{"", "invalid", "0", "-1", "+1"} {
		if _, err := Update(t.Context(), c, id, UpdateOptions{Hours: &hours}); err == nil {
			t.Errorf("Update accepted ID %q", id)
		}
		if err := Delete(t.Context(), c, id); err == nil {
			t.Errorf("Delete accepted ID %q", id)
		}
	}
	if _, err := Update(t.Context(), c, "4", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
}

func TestInvalidReferenceIDs(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "+1", "1/2", "18446744073709551616"} {
		for _, tt := range []struct {
			resource string
			create   CreateOptions
			list     ListOptions
			update   UpdateOptions
		}{
			{"user", CreateOptions{UserID: id, ProjectID: "2", TaskID: "3"}, ListOptions{UserID: id}, UpdateOptions{UserID: &id}},
			{"project", CreateOptions{UserID: "1", ProjectID: id, TaskID: "3"}, ListOptions{ProjectID: id}, UpdateOptions{ProjectID: &id}},
			{"task", CreateOptions{UserID: "1", ProjectID: "2", TaskID: id}, ListOptions{TaskID: id}, UpdateOptions{TaskID: &id}},
		} {
			want := "invalid " + tt.resource + " ID"
			if _, err := Create(t.Context(), c, tt.create); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Create %s %q: got %v, want %s", tt.resource, id, err, want)
			}
			if id != "" {
				if _, err := List(t.Context(), c, tt.list); err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("List %s %q: got %v, want %s", tt.resource, id, err, want)
				}
			}
			if _, err := Update(t.Context(), c, "4", tt.update); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Update %s %q: got %v, want %s", tt.resource, id, err, want)
			}
		}
	}
}

func TestTimeslipAPIErrors(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			req.Body.Close()
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})}}
	hours := "2"
	if _, err := List(t.Context(), c, ListOptions{}); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("List: expected API error 404, got %v", err)
	}
	if got, err := Update(t.Context(), c, "4", UpdateOptions{Hours: &hours}); got != (Timeslip{}) || err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("Update: expected zero timeslip and API error 404, got %+v, %v", got, err)
	}
	if err := Delete(t.Context(), c, "4"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("Delete: expected API error 404, got %v", err)
	}
}

func TestCreateFailure(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		var payload map[string]map[string]string
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["timeslip"]["comment"] != "Review" {
			t.Error("missing comment")
		}
		return &http.Response{StatusCode: http.StatusUnprocessableEntity, Body: http.NoBody}, nil
	})}}
	if _, err := Create(t.Context(), c, CreateOptions{UserID: "1", ProjectID: "2", TaskID: "3", Comment: "Review"}); err == nil || !strings.Contains(err.Error(), "422") {
		t.Errorf("expected API error 422, got %v", err)
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/timeslips/42", `{"timeslip":{"hours":"2.50","task":"/tasks/7","dated_on":"2026-01-02"}}`)
	got, err := Get(t.Context(), c, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.Hours != "2.50" || got.TaskURL != "/tasks/7" || got.DatedOn != "2026-01-02" {
		t.Errorf("unexpected timeslip: %+v", got)
	}
	if _, err := Get(t.Context(), testutil.NoRequests(t), "0"); err == nil {
		t.Error("accepted zero ID")
	}
	testutil.CheckGETByIDErrors(t, Get, "/timeslips", "timeslip")
}

package freeagent

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"
)

type timeslipTransport func(*http.Request) (*http.Response, error)

func (f timeslipTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestTimeslipWrites(t *testing.T) {
	empty, hours := "", "1.5"
	for _, tt := range []struct {
		name, method, path string
		fields             map[string]string
		write              func(*Client) (Timeslip, error)
	}{
		{
			name: "create", method: http.MethodPost, path: "/timeslips",
			fields: map[string]string{
				"user": BaseURL + "/users/1", "project": BaseURL + "/projects/2",
				"task": BaseURL + "/tasks/3", "dated_on": "2026-12-01", "hours": hours,
			},
			write: func(c *Client) (Timeslip, error) {
				return c.CreateTimeslip(CreateTimeslipOptions{
					UserID: "1", ProjectID: "2", TaskID: "3", DatedOn: "2026-12-01", Hours: hours,
				})
			},
		},
		{
			name: "update leaves comment unchanged", method: http.MethodPut, path: "/timeslips/4",
			fields: map[string]string{"hours": hours},
			write: func(c *Client) (Timeslip, error) {
				return c.UpdateTimeslip("4", UpdateTimeslipOptions{Hours: &hours})
			},
		},
		{
			name: "update clears comment", method: http.MethodPut, path: "/timeslips/4",
			fields: map[string]string{"comment": ""},
			write: func(c *Client) (Timeslip, error) {
				return c.UpdateTimeslip("4", UpdateTimeslipOptions{Comment: &empty})
			},
		},
		{
			name: "delete", method: http.MethodDelete, path: "/timeslips/4",
			write: func(c *Client) (Timeslip, error) {
				return Timeslip{}, c.DeleteTimeslip("4")
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != tt.method || req.URL.String() != BaseURL+tt.path {
					t.Errorf("request = %s %s, want %s %s", req.Method, req.URL, tt.method, BaseURL+tt.path)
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

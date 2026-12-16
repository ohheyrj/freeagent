package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetAttachmentContent(t *testing.T) {
	const metadata = `{"attachment":{"content_src":"https://example.com/receipt.pdf?signature=abc"}}`
	const binary = "\x00\xffPDF\n"
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"raw bytes", http.StatusOK, binary, ""},
		{"download failed", http.StatusForbidden, "denied", "403"},
		{"at limit", http.StatusOK, strings.Repeat("a", maxAttachmentSize), ""},
		{"over limit", http.StatusOK, strings.Repeat("a", maxAttachmentSize+1), "exceeds the maximum download size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &Client{AccessToken: "test-token", HTTPClient: &http.Client{
				Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if req.Method != http.MethodGet {
						t.Fatalf("method = %s, want GET", req.Method)
					}
					if calls == 1 {
						if req.URL.String() != BaseURL+"/attachments/9" || req.Header.Get("Authorization") != "Bearer test-token" {
							t.Fatalf("expected authenticated metadata request, got %s", req.URL)
						}
						return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(metadata))}, nil
					}
					if calls != 2 || req.URL.String() != "https://example.com/receipt.pdf?signature=abc" {
						t.Fatalf("unexpected download request: %s", req.URL)
					}
					if req.Header.Get("Authorization") != "" {
						t.Fatal("download request included Authorization")
					}
					return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
				}),
			}}
			got, err := client.GetAttachmentContent("9")
			if calls != 2 {
				t.Fatalf("sent %d requests, want 2", calls)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || got != nil {
					t.Fatalf("got %d bytes and %v, want nil and error containing %q", len(got), err, tc.wantErr)
				}
				return
			}
			if err != nil || string(got) != tc.body {
				t.Fatalf("got %d bytes and %v, want original %d bytes", len(got), err, len(tc.body))
			}
		})
	}
}

func TestGetAttachmentContentRejectsInvalidID(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid ID triggered a request to %s", req.URL)
			return nil, nil
		}),
	}}
	for _, id := range []string{"", "0", "-1", "abc", "9/content"} {
		if _, err := client.GetAttachmentContent(id); err == nil {
			t.Errorf("GetAttachmentContent(%q) returned no error", id)
		}
	}
}

func TestGetAttachmentContentMissingURL(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"attachment":{}}`))}, nil
		}),
	}}
	if _, err := client.GetAttachmentContent("9"); err == nil || !strings.Contains(err.Error(), "no content URL") {
		t.Fatalf("expected missing content URL error, got %v", err)
	}
}

func TestGetAttachment(t *testing.T) {
	const fixture = `{"attachment":{
		"url":"https://api.freeagent.com/v2/attachments/9",
		"file_name":"receipt.pdf",
		"content_type":"application/pdf",
		"file_size":7673,
		"description":"Office supplies",
		"content_src":"https://example.com/receipt.pdf",
		"content_src_medium":"https://example.com/medium.png",
		"content_src_small":"https://example.com/small.png",
		"expires_at":"2026-12-13T12:00:00Z"
	}}`
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/attachments/9"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Fatalf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixture))}, nil
		}),
	}}

	got, err := client.GetAttachment("9")
	if err != nil {
		t.Fatal(err)
	}
	want := Attachment{
		URL:              "https://api.freeagent.com/v2/attachments/9",
		FileName:         "receipt.pdf",
		ContentType:      "application/pdf",
		FileSize:         7673,
		Description:      "Office supplies",
		ContentSrc:       "https://example.com/receipt.pdf",
		ContentSrcMedium: "https://example.com/medium.png",
		ContentSrcSmall:  "https://example.com/small.png",
		ExpiresAt:        "2026-12-13T12:00:00Z",
	}
	if calls != 1 || got != want {
		t.Errorf("made %d requests and got %+v; want 1 request and %+v", calls, got, want)
	}
}

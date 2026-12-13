package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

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

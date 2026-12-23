package attachments

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetContent(t *testing.T) {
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
			client, err := freeagent.NewClient(freeagent.Config{AccessToken: "test-token", HTTPClient: &http.Client{
				Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
					calls++
					if req.Method != http.MethodGet {
						t.Fatalf("method = %s, want GET", req.Method)
					}
					if calls == 1 {
						if req.URL.String() != freeagent.DefaultBaseURL+"/attachments/9" || req.Header.Get("Authorization") != "Bearer test-token" {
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
			}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := GetContent(t.Context(), client, "9")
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

func TestGetContentRejectsInvalidID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "abc", "9/content"} {
		if _, err := GetContent(t.Context(), client, id); err == nil {
			t.Errorf("GetContent(%q) returned no error", id)
		}
	}
}

func TestGetContentMissingURL(t *testing.T) {
	client := testutil.MockSingleGET(t, "/attachments/9", `{"attachment":{}}`)
	if _, err := GetContent(t.Context(), client, "9"); err == nil || !strings.Contains(err.Error(), "no content URL") {
		t.Fatalf("expected missing content URL error, got %v", err)
	}
}

func TestGet(t *testing.T) {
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
	client := testutil.MockSingleGET(t, "/attachments/9", fixture)
	got, err := Get(t.Context(), client, "9")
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
	if got != want {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

func TestGetRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/attachments/9", "{")
	if _, err := Get(t.Context(), client, "9"); err == nil {
		t.Fatal("expected a decoding error")
	}
}

func TestGetContentDownloadErrors(t *testing.T) {
	for _, stage := range []string{"request", "read"} {
		t.Run(stage, func(t *testing.T) {
			failure := errors.New("download interrupted")
			client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() == freeagent.DefaultBaseURL+"/attachments/9" {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"attachment":{"content_src":"https://example.com/file"}}`))}, nil
				}
				if req.URL.String() != "https://example.com/file" {
					t.Fatalf("unexpected URL: %s", req.URL)
				}
				if stage == "request" {
					return nil, failure
				}
				body := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(failure))
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
			})}}
			if got, err := GetContent(t.Context(), client, "9"); got != nil || !errors.Is(err, failure) {
				t.Fatalf("got %d bytes and %v, want nil and download error", len(got), err)
			}
		})
	}
}

func TestGetContentCancelDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"attachment":{"content_src":"https://example.test/file"}}`))}, nil
		}
		cancel()
		if !errors.Is(r.Context().Err(), context.Canceled) {
			t.Fatal("download did not inherit caller cancellation")
		}
		return nil, r.Context().Err()
	})}}
	got, err := GetContent(ctx, client, "9")
	if got != nil || !errors.Is(err, context.Canceled) || calls != 2 {
		t.Fatalf("expected cancellation while downloading, got %v after %d requests", err, calls)
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "attachment ID", "42", "/attachments/42")
}

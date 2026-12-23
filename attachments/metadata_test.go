package attachments

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetRequiresAttachmentEnvelope(t *testing.T) {
	for _, body := range []string{`{}`, `{"attachment":null}`} {
		t.Run(body, func(t *testing.T) {
			client := testutil.MockSingleGET(t, "/attachments/9", body)
			if got, err := Get(t.Context(), client, "9"); err == nil || got != (Attachment{}) {
				t.Fatalf("got (%+v, %v), want zero attachment and error", got, err)
			}
		})
	}
}

func TestGetContentMalformedDownloadURL(t *testing.T) {
	client := testutil.MockSingleGET(t, "/attachments/9", `{"attachment":{"content_src":"https://example.test/%zz"}}`)
	got, err := GetContent(t.Context(), client, "9")
	if got != nil || !errors.Is(err, url.EscapeError("%zz")) {
		t.Fatalf("got %q, %v; want nil and invalid URL escape", got, err)
	}
}

type metadataBody struct {
	io.Reader
	cancel context.CancelFunc
}

func (b metadataBody) Close() error {
	b.cancel()
	return nil
}

func TestGetContentCanceledAfterMetadata(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != freeagent.DefaultBaseURL+"/attachments/9" {
			t.Fatalf("unexpected download after cancellation: %s", r.URL)
		}
		body := strings.NewReader(`{"attachment":{"content_src":"https://example.test/file"}}`)
		return &http.Response{StatusCode: http.StatusOK, Body: metadataBody{body, cancel}}, nil
	})}}
	if got, err := GetContent(ctx, client, "9"); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %q, %v; want nil and cancellation", got, err)
	}
}

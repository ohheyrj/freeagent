package attachments

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const maxAttachmentSize = 20 << 20 // 20 MiB

// Get fetches metadata and temporary download URLs by internal
// numeric attachment ID. It does not download the file or check its parent.
func Get(ctx context.Context, c *freeagent.Client, attachmentID string) (Attachment, error) {
	if err := validate.ID("attachment", attachmentID); err != nil {
		return Attachment{}, err
	}

	path := endpoint.Attachments + "/" + attachmentID
	result, err := response.Get[Attachment](ctx, c, path, "attachment")
	if err != nil {
		return Attachment{}, fmt.Errorf("fetch attachment: %w", err)
	}
	return result, nil
}

// GetContent returns the original file as raw bytes. It calls [Get]
// with the internal numeric attachment ID, then downloads the
// file from its temporary URL. Files larger than 20 MiB return an error
// rather than partial content.
func GetContent(ctx context.Context, c *freeagent.Client, attachmentID string) ([]byte, error) {
	attachment, err := Get(ctx, c, attachmentID)
	if err != nil {
		return nil, err
	}

	if attachment.ContentSrc == "" {
		return nil, fmt.Errorf("no content URL available for attachment %s", attachmentID)
	}

	// Avoid sending the FreeAgent bearer token to the download host.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, attachment.ContentSrc, nil)
	if err != nil {
		return nil, fmt.Errorf("build attachment request: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download attachment %s: %w", attachmentID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download attachment %s: unexpected HTTP status %d",
			attachmentID, resp.StatusCode)
	}

	content, err := io.ReadAll(io.LimitReader(resp.Body, maxAttachmentSize+1))
	if err != nil {
		return nil, fmt.Errorf("read attachment %s: %w", attachmentID, err)
	}

	if len(content) > maxAttachmentSize {
		return nil, fmt.Errorf("attachment %s exceeds the maximum download size of %d bytes",
			attachmentID, maxAttachmentSize)
	}

	return content, nil
}

// Delete removes an attachment by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, attachmentID string) error {
	return resource.Delete(ctx, c, "attachment", endpoint.Attachments, attachmentID)
}

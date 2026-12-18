package freeagent

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// Attachment describes a file and its temporary download URLs. FileSize is
// measured in bytes. ExpiresAt indicates when the ContentSrc URLs expire.
type Attachment struct {
	URL              string `json:"url"`
	ContentSrc       string `json:"content_src"`
	ContentSrcMedium string `json:"content_src_medium"`
	ContentSrcSmall  string `json:"content_src_small"`
	ExpiresAt        string `json:"expires_at"`
	ContentType      string `json:"content_type"`
	FileName         string `json:"file_name"`
	FileSize         int    `json:"file_size"`
	Description      string `json:"description"`
}

const maxAttachmentSize = 20 << 20 // 20 MiB

// GetAttachment fetches metadata and temporary download URLs by internal
// numeric attachment ID. It does not download the file or check its parent.
func (c *Client) GetAttachment(attachmentID string) (Attachment, error) {
	// TODO: Move ID validation to internal/validate.
	n, err := strconv.ParseUint(attachmentID, 10, 64)
	if err != nil || n == 0 {
		return Attachment{}, fmt.Errorf("invalid attachment ID %q: must be a positive integer", attachmentID)
	}

	var result struct {
		Attachment Attachment `json:"attachment"`
	}
	endpoint := "/attachments/" + attachmentID
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return Attachment{}, fmt.Errorf("fetch attachment: %w", err)
	}
	return result.Attachment, nil
}

// GetAttachmentContent returns the original file as raw bytes. It calls
// GetAttachment with the internal numeric attachment ID, then downloads the
// file from its temporary URL. Files larger than 20 MiB return an error
// rather than partial content.
func (c *Client) GetAttachmentContent(attachmentID string) ([]byte, error) {
	attachment, err := c.GetAttachment(attachmentID)
	if err != nil {
		return nil, err
	}

	if attachment.ContentSrc == "" {
		return nil, fmt.Errorf("no content URL available for attachment %s", attachmentID)
	}

	// Avoid sending the FreeAgent bearer token to the download host.
	resp, err := c.HTTPClient.Get(attachment.ContentSrc)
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

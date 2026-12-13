package freeagent

import (
	"fmt"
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

// GetAttachment fetches metadata and temporary download URLs by internal
// numeric attachment ID. It does not download the file or check its parent.
func (c *Client) GetAttachment(attachmentID string) (Attachment, error) {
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

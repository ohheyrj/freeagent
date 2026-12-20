package attachments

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

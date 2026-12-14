package transform

// Sentinel values written when thumbnail generation is skipped or fails.
// The UI treats these as a terminal "No preview" state instead of spinning.
const (
	NoPreviewThumbnailKey = "__no_preview__"
	NoPreviewContentType  = "application/x-damask-no-preview"
)

// IsNoPreviewThumbnail reports whether a stored thumbnail key/content-type
// represents a permanent no-preview outcome.
func IsNoPreviewThumbnail(key, contentType string) bool {
	return key == NoPreviewThumbnailKey || contentType == NoPreviewContentType
}

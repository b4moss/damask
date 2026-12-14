package storage

import "fmt"

// SVGPreviewKey returns the storage key for a sanitized SVG preview copy.
// The original asset object remains unchanged at its own storage key.
func SVGPreviewKey(workspaceID, assetID, versionID string) string {
	return fmt.Sprintf("%s/%s/versions/%s/preview.svg", workspaceID, assetID, versionID)
}

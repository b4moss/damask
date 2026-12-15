package service

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"

	"damask/server/internal/storage"
	"damask/server/internal/transform"
)

// storeSanitizedSVGPreview writes a sanitized SVG copy for preview/detail views.
// The original object at its storage key is left unchanged. Failures are logged
// by callers; this helper returns the error so callers can decide.
func storeSanitizedSVGPreview(
	ctx context.Context,
	stor storage.Storage,
	workspaceID, assetID, versionID, filePath string,
) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read svg: %w", err)
	}
	sanitized, err := transform.SanitizeSVG(raw)
	if err != nil {
		return fmt.Errorf("sanitize svg: %w", err)
	}
	key := storage.SVGPreviewKey(workspaceID, assetID, versionID)
	if err := stor.Put(ctx, key, bytes.NewReader(sanitized)); err != nil {
		return fmt.Errorf("store svg preview: %w", err)
	}
	slog.DebugContext(ctx, "stored sanitized svg preview", "storage_key", key)
	return nil
}

func maybeStoreSanitizedSVGPreview(
	ctx context.Context,
	stor storage.Storage,
	workspaceID, assetID, versionID, mimeType, filePath string,
) {
	if stor == nil || !transform.IsSVGMime(mimeType) {
		return
	}
	if err := storeSanitizedSVGPreview(ctx, stor, workspaceID, assetID, versionID, filePath); err != nil {
		slog.WarnContext(ctx, "svg preview sanitize failed",
			"asset_id", assetID, "version_id", versionID, "error", err)
	}
}

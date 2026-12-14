package api

import (
	"io"
	"mime"
	"strconv"

	"damask/server/internal/storage"
	"damask/server/internal/transform"

	"github.com/gofiber/fiber/v3"
)

// streamAssetFile serves either the sanitized SVG preview (default) or the
// unchanged original when download=1. Non-SVG assets are unchanged: original
// bytes with inline disposition.
func (s *Server) streamAssetFile(
	c fiber.Ctx,
	mimeType, filename, originalKey, workspaceID, assetID, versionID string,
	size int64,
) error {
	download := c.Query("download") == "1" || c.Query("download") == "true"
	key := originalKey
	disposition := "inline"

	if transform.IsSVGMime(mimeType) {
		if download {
			disposition = "attachment"
		} else if previewKey := storage.SVGPreviewKey(workspaceID, assetID, versionID); previewKey != "" {
			if _, err := s.storage.Stat(c.Context(), previewKey); err == nil {
				key = previewKey
			}
			disposition = "inline"
		}
	}

	rc, err := s.storage.Get(c.Context(), key)
	if err != nil {
		return errRes(c, fiber.StatusNotFound, "file not found")
	}
	contentLength := size
	if key != originalKey {
		contentLength = 0
	}
	return sendFileStream(c, rc, mimeType, filename, disposition, contentLength)
}

func sendFileStream(
	c fiber.Ctx,
	rc io.ReadCloser,
	mimeType, filename, disposition string,
	size int64,
) error {
	c.Set("Content-Type", mimeType)
	c.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{apiFilenameKey: filename}))
	if size > 0 {
		c.Set("Content-Length", strconv.FormatInt(size, 10))
	}
	return c.SendStream(rc)
}

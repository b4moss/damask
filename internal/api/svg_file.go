package api

import (
	"fmt"
	"io"
	"mime"
	"strconv"
	"strings"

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
	c.Set("Accept-Ranges", "bytes")

	if size > 0 {
		start, end, status := parseBytesRange(c.Get("Range"), size)
		switch status {
		case rangeOK:
			if _, err := io.CopyN(io.Discard, rc, start); err != nil {
				_ = rc.Close()
				return errRes(c, fiber.StatusRequestedRangeNotSatisfiable, "invalid range")
			}
			length := end - start + 1
			c.Status(fiber.StatusPartialContent)
			c.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
			c.Set("Content-Length", strconv.FormatInt(length, 10))
			return c.SendStream(io.NopCloser(io.LimitReader(rc, length)))
		case rangeUnsatisfiable:
			_ = rc.Close()
			c.Set("Content-Range", fmt.Sprintf("bytes */%d", size))
			return errRes(c, fiber.StatusRequestedRangeNotSatisfiable, "range not satisfiable")
		}
		c.Set("Content-Length", strconv.FormatInt(size, 10))
	}
	return c.SendStream(rc)
}

type rangeStatus int

const (
	rangeNone rangeStatus = iota
	rangeOK
	rangeUnsatisfiable
)

// parseBytesRange parses a single "bytes=start-end" Range header.
// end is inclusive.
//
// Per RFC 9110, unknown range units and headers that cannot be parsed are
// ignored (rangeNone → full 200). Syntactically valid but unsatisfiable
// ranges (e.g. start past EOF, or end < start) return rangeUnsatisfiable (416).
func parseBytesRange(header string, size int64) (start, end int64, status rangeStatus) {
	header = strings.TrimSpace(header)
	if header == "" || size <= 0 {
		return 0, 0, rangeNone
	}
	if !strings.HasPrefix(header, "bytes=") {
		return 0, 0, rangeNone
	}
	spec := strings.TrimPrefix(header, "bytes=")
	// Only the first range is supported.
	if i := strings.IndexByte(spec, ','); i >= 0 {
		spec = spec[:i]
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, rangeNone
	}

	end = size - 1
	if parts[0] == "" {
		// suffix form: bytes=-N
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, rangeNone
		}
		if suffix <= 0 {
			return 0, 0, rangeUnsatisfiable
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, end, rangeOK
	}

	start, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || start < 0 {
		return 0, 0, rangeNone
	}
	if start >= size {
		return 0, 0, rangeUnsatisfiable
	}
	if parts[1] != "" {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, rangeNone
		}
		if end < start {
			return 0, 0, rangeUnsatisfiable
		}
		if end >= size {
			end = size - 1
		}
	}
	return start, end, rangeOK
}

package transform

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"

	"damask/server/internal/storage"
)

const (
	defaultQuality = 75
	thumbnailSize  = 400
)

type Thumbnailer interface {
	GenerateThumbnailData(
		ctx context.Context,
		storage storage.Storage,
		mimeType, storageKey string,
	) (data []byte, ext string, peaks []float64, err error)
}

func NewThumbnailer(transformer Transformer) Thumbnailer {
	return &thumbnailer{transformer}
}

type thumbnailer struct {
	transformer Transformer
}

// generateThumbnailData produces thumbnail bytes and a file extension for any
// supported MIME type. It returns (nil, "", nil, nil) for types that are unsupported
// or skipped (e.g. video when ffmpeg is unavailable) — callers should no-op.
// For audio, peaks holds normalized amplitude buckets for the interactive player.
func (t *thumbnailer) GenerateThumbnailData(
	ctx context.Context,
	storage storage.Storage,
	mimeType, storageKey string,
) (data []byte, ext string, peaks []float64, err error) {
	if !isSupportedThumbnailMime(mimeType) {
		slog.DebugContext(ctx, "thumbnail: unsupported MIME type, skipping", "mime_type", mimeType)
		return nil, "", nil, nil
	}

	rc, err := storage.Get(ctx, storageKey)
	if err != nil {
		return nil, "", nil, err
	}
	defer rc.Close()

	switch {
	case mimeType == "image/gif":
		if !t.transformer.FFmpegAvailable() {
			slog.DebugContext(
				ctx,
				"thumbnail: ffmpeg not available, falling back to static thumbnail for gif",
				"storage_key",
				storageKey,
			)
			data, ext, err = t.ThumbnailFromImage(rc)
			return data, ext, nil, err
		}
		data, ext, err = t.ThumbnailFromVideo(ctx, rc, mimeType)
		return data, ext, nil, err

	case NeedsMagickRaster(mimeType):
		data, ext, err = t.ThumbnailFromMagickRaster(ctx, rc, mimeType)
		return data, ext, nil, err

	case IsImageMime(mimeType):
		data, ext, err = t.ThumbnailFromImage(rc)
		return data, ext, nil, err

	case IsVideoMime(mimeType):
		if !t.transformer.FFmpegAvailable() {
			slog.DebugContext(ctx, "thumbnail: ffmpeg not available, skipping video", "storage_key", storageKey)
			return nil, "", nil, nil
		}
		data, ext, err = t.ThumbnailFromVideo(ctx, rc, mimeType)
		return data, ext, nil, err

	case IsPdfMime(mimeType):
		data, ext, err = t.ThumbnailFromPDF(ctx, rc, mimeType)
		return data, ext, nil, err

	case IsAudioMime(mimeType):
		return t.ThumbnailFromAudio(ctx, rc, mimeType)

	case IsDocumentMime(mimeType):
		if !t.transformer.LibreOfficeAvailable() {
			slog.DebugContext(ctx, "thumbnail: soffice not available, skipping document", "storage_key", storageKey)
			return nil, "", nil, nil
		}
		docData, docExt, docErr := t.ThumbnailFromDocument(ctx, rc, mimeType)
		if docErr != nil {
			slog.WarnContext(
				ctx,
				"thumbnail: soffice document conversion failed, skipping",
				"storage_key",
				storageKey,
				"error",
				docErr,
			)
			return nil, "", nil, nil
		}
		return docData, docExt, nil, nil

	case IsTextMime(mimeType):
		data, ext, err = t.ThumbnailFromText(ctx, rc, mimeType)
		return data, ext, nil, err

	default: // IsFontMime(mimeType), guaranteed by isSupportedThumbnailMime above
		data, ext, err = t.ThumbnailFromFontFile(ctx, rc, mimeType, storageKey)
		return data, ext, nil, err
	}
}

func isSupportedThumbnailMime(mimeType string) bool {
	return mimeType == "image/gif" ||
		IsImageMime(mimeType) ||
		IsVideoMime(mimeType) ||
		IsPdfMime(mimeType) ||
		IsAudioMime(mimeType) ||
		IsDocumentMime(mimeType) ||
		IsTextMime(mimeType) ||
		IsFontMime(mimeType)
}

func (t *thumbnailer) ThumbnailFromImage(rc io.ReadCloser) ([]byte, string, error) {
	data, _, err := t.transformer.ImageResize(rc, ResizeParams{
		Width:   thumbnailSize,
		Height:  thumbnailSize,
		Fit:     "contain",
		Quality: defaultQuality,
		Format:  FormatJPEG,
	})
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatJPEG), nil
}

// ThumbnailFromMagickRaster rasterizes formats Go cannot decode (SVG, later PSD)
// to a PNG thumbnail via ImageMagick.
func (t *thumbnailer) ThumbnailFromMagickRaster(
	ctx context.Context,
	rc io.ReadCloser,
	mimeType string,
) ([]byte, string, error) {
	if !t.transformer.ImageMagickAvailable() {
		slog.DebugContext(ctx, "thumbnail: convert not available, skipping magick raster", "mime_type", mimeType)
		return nil, "", nil
	}
	data, err := MagickRasterizePNG(ctx, rc, mimeType)
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatPNG), nil
}

func (t *thumbnailer) ThumbnailFromText(
	ctx context.Context,
	rc io.ReadCloser,
	_ string,
) ([]byte, string, error) {
	text := make([]byte, 4096) //nolint:mnd // cap thumbnail text at 4KB
	n, err := rc.Read(text)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, "", err
	}
	text = text[:n]
	data, err := t.transformer.GenerateImageOfText(ctx, ImageOfTextOptions{TextContent: string(text)})
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatPNG), nil
}

func (t *thumbnailer) ThumbnailFromFontFile(
	ctx context.Context,
	rc io.ReadCloser,
	_ string,
	fileName string,
) ([]byte, string, error) {
	text := filepath.Base(fileName) + "\n\nThe quick brown fox jumps over the lazy dog."
	data, err := t.transformer.GenerateImageOfText(ctx, ImageOfTextOptions{
		TextContent: text,
		FontFile:    rc,
	})
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatPNG), nil
}

func (t *thumbnailer) ThumbnailFromVideo(
	ctx context.Context,
	rc io.ReadCloser,
	mimeType string,
) ([]byte, string, error) {
	srcExt := MimeToExt(mimeType)
	tmpPath, cleanup, err := writeToTempFile(ctx, rc, srcExt)
	if err != nil {
		return nil, "", err
	}
	defer cleanup()
	data, err := t.transformer.VideoClipThumbnail(ctx, tmpPath, VideoClipParams{})
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatMP4), nil
}

func (t *thumbnailer) ThumbnailFromPDF(ctx context.Context, rc io.ReadCloser, mimeType string) ([]byte, string, error) {
	if !t.transformer.ImageMagickAvailable() {
		slog.DebugContext(ctx, "thumbnail: convert not available, skipping PDF thumbnail")
		return nil, "", nil
	}
	data, ct, err := t.transformer.PDFSlideshowThumbnail(ctx, rc, mimeType)
	if err != nil {
		return nil, "", err
	}
	ext := FormatExtension(FormatMP4)
	if ct == MimeImageJPEG {
		ext = FormatExtension(FormatJPEG)
	}
	return data, ext, nil
}

func (t *thumbnailer) ThumbnailFromDocument(
	ctx context.Context,
	rc io.ReadCloser,
	mimeType string,
) ([]byte, string, error) {
	data, err := t.transformer.DocumentThumbnail(ctx, rc, mimeType)
	if err != nil {
		return nil, "", err
	}
	return data, FormatExtension(FormatPNG), nil
}

func (t *thumbnailer) ThumbnailFromAudio(
	ctx context.Context,
	rc io.ReadCloser,
	mimeType string,
) ([]byte, string, []float64, error) {
	result, err := t.transformer.AudioWaveform(ctx, rc, mimeType)
	if err != nil {
		return nil, "", nil, err
	}
	if len(result.PNG) == 0 {
		slog.WarnContext(ctx, "thumbnail: empty waveform for audio", "mime_type", mimeType)
		return nil, "", nil, nil
	}
	return result.PNG, MimeToExt(result.ContentType), result.Peaks, nil
}

package transform

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"

	"damask/server/internal/telemetry"

	"go.opentelemetry.io/otel/attribute"
)

// MagickRasterizePNG rasterizes the first image/page/layer of src to PNG via
// ImageMagick. It is the reusable path for formats Go's image package cannot
// decode (SVG today; PSD and similar formats reuse this later).
//
// The "[0]" index selects the flattened composite / first frame.
func MagickRasterizePNG(ctx context.Context, src io.Reader, mimeType string) (data []byte, err error) {
	ctx, span := telemetry.StartSpan(ctx, "transform.magick.rasterize_png",
		attribute.String("damask.mimeType", mimeType),
	)
	defer func() {
		telemetry.EndSpan(span, err)
		slog.DebugContext(ctx, "magick.rasterize_png completed", "error", err)
	}()

	ext := MimeToExt(mimeType)
	switch {
	case IsSVGMime(mimeType):
		ext = ".svg"
	case IsPhotoshopMime(mimeType):
		ext = ".psd"
	}

	tmpPath, cleanup, err := writeToTempFile(ctx, src, ext)
	if err != nil {
		return nil, fmt.Errorf("temp file: %w", err)
	}
	defer cleanup()

	output := tmpPath + "_raster.png"
	defer os.Remove(output)

	var stderr bytes.Buffer
	args := magickRasterArgs(tmpPath, output, thumbnailSize)
	cmd := exec.CommandContext(ctx, "convert", args...) //nolint:gosec // validated args
	cmd.Stderr = &stderr
	span.SetAttributes(attribute.String("transform.command", cmd.String()))

	slog.DebugContext(ctx, "running magick rasterize", "command", cmd.String())
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("convert failed: %w — stderr: %s", err, stderr.String())
	}

	data, err = os.ReadFile(output)
	if err != nil {
		return nil, fmt.Errorf("read raster png: %w", err)
	}
	return data, nil
}

// magickRasterArgs builds convert arguments for first-frame PNG rasterization.
// Resource limit flags are applied by MagickResourceLimitArgs (issue #9).
func magickRasterArgs(inputPath, outputPath string, maxEdge int) []string {
	args := append([]string{}, MagickResourceLimitArgs()...)
	args = append(args,
		"-density", "144",
		inputPath+"[0]",
		"-resize", strconv.Itoa(maxEdge)+"x"+strconv.Itoa(maxEdge)+">",
		outputPath,
	)
	return args
}

// MagickResourceLimitArgs returns ImageMagick -limit flags.
// Defaults are conservative; issue #9 tightens Dockerfile policy alongside these.
func MagickResourceLimitArgs() []string {
	return []string{
		"-limit", "memory", "256MiB",
		"-limit", "map", "512MiB",
		"-limit", "disk", "1GiB",
		"-limit", "area", "128MP",
	}
}

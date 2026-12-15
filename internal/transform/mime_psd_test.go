package transform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectMimeType_PSD(t *testing.T) {
	// Photoshop files sniff as octet-stream; extension fallback must win.
	path := filepath.Join(t.TempDir(), "flat.psd")
	content := []byte("8BPS\x00\x01fake photoshop payload")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}
	got, err := DetectMimeType(path)
	if err != nil {
		t.Fatal(err)
	}
	if !IsPhotoshopMime(got) {
		t.Fatalf("got %q, want photoshop mime", got)
	}
}

func TestNeedsMagickRaster(t *testing.T) {
	if !NeedsMagickRaster(MimeImageSVG) {
		t.Fatal("SVG should use Magick raster")
	}
	if !NeedsMagickRaster(MimeImagePSD) {
		t.Fatal("PSD should use Magick raster")
	}
	if NeedsMagickRaster(MimeImageJPEG) {
		t.Fatal("JPEG should not use Magick raster")
	}
}

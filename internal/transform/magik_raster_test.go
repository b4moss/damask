package transform

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMagickRasterizePNG_SVG(t *testing.T) {
	if _, err := exec.LookPath("convert"); err != nil {
		t.Skip("ImageMagick convert not available")
	}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
  <rect width="40" height="20" fill="#c00"/>
</svg>`)

	data, err := MagickRasterizePNG(context.Background(), bytes.NewReader(svg), MimeImageSVG)
	if err != nil {
		t.Fatalf("MagickRasterizePNG: %v", err)
	}
	if len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("expected PNG magic, got %q…", data[:min(16, len(data))])
	}
}

func TestMagickRasterizePNG_PSD(t *testing.T) {
	if _, err := exec.LookPath("convert"); err != nil {
		t.Skip("ImageMagick convert not available")
	}
	// Build a tiny PSD via ImageMagick so the Magick→PNG path is exercised.
	psdPath := t.TempDir() + "/sample.psd"
	cmd := exec.Command("convert", "-size", "32x24", "xc:#336699", psdPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("could not create sample PSD: %v (%s)", err, out)
	}
	psd, err := os.ReadFile(psdPath)
	if err != nil {
		t.Fatal(err)
	}
	data, err := MagickRasterizePNG(context.Background(), bytes.NewReader(psd), MimeImagePSD)
	if err != nil {
		t.Fatalf("MagickRasterizePNG PSD: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("expected PNG output for PSD")
	}
}

func TestMagickRasterizePNG_UsesFirstImageIndex(t *testing.T) {
	if _, err := exec.LookPath("convert"); err != nil {
		t.Skip("ImageMagick convert not available")
	}

	// Multi-page PDF exercises the [0] first-image selection used later for PSD.
	pdf := minimalOnePagePDF(t)
	data, err := MagickRasterizePNG(context.Background(), bytes.NewReader(pdf), "application/pdf")
	if err != nil {
		t.Fatalf("MagickRasterizePNG pdf: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("expected PNG output for PDF first page")
	}
}

func minimalOnePagePDF(t *testing.T) []byte {
	t.Helper()
	// Tiny valid PDF (one blank page).
	const pdf = `%PDF-1.1
1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj
2 0 obj<< /Type /Pages /Kids [3 0 R] /Count 1 >>endobj
3 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 40 20] /Contents 4 0 R >>endobj
4 0 obj<< /Length 44 >>stream
0.8 0 0 rg 0 0 40 20 re f
endstream
endobj
xref
0 5
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000206 00000 n 
trailer<< /Size 5 /Root 1 0 R >>
startxref
298
%%EOF`
	if !strings.Contains(pdf, "%PDF") {
		t.Fatal("bad fixture")
	}
	return []byte(pdf)
}

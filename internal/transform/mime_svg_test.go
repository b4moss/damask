package transform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectMimeType_SVG(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  []byte
		want     string
	}{
		{
			name:     "xml prolog svg by extension",
			filename: "logo.svg",
			content:  []byte(`<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`),
			want:     MimeImageSVG,
		},
		{
			name:     "bare svg by content",
			filename: "icon.svg",
			content:  []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>`),
			want:     MimeImageSVG,
		},
		{
			name:     "svg content without svg extension",
			filename: "drawing.xml",
			content:  []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`),
			want:     MimeImageSVG,
		},
		{
			name:     "svg extension with whitespace before root",
			filename: "padded.svg",
			content:  []byte("\n\t<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"),
			want:     MimeImageSVG,
		},
		{
			name:     "non-svg xml keeps text/xml",
			filename: "data.xml",
			content:  []byte(`<?xml version="1.0"?><root><item>1</item></root>`),
			want:     "text/xml",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.filename)
			if err := os.WriteFile(path, tc.content, 0644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			got, err := DetectMimeType(path)
			if err != nil {
				t.Fatalf("DetectMimeType: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsSVGMime(t *testing.T) {
	if !IsSVGMime(MimeImageSVG) {
		t.Fatal("expected image/svg+xml to be SVG")
	}
	if IsSVGMime(MimeImagePNG) {
		t.Fatal("PNG must not be treated as SVG")
	}
}

func TestMimeToExt_SVG(t *testing.T) {
	ext := MimeToExt(MimeImageSVG)
	if ext != ".svg" && ext != ".svgz" {
		t.Fatalf("MimeToExt(svg) = %q, want .svg", ext)
	}
}

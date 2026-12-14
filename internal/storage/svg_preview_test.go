package storage

import "testing"

func TestSVGPreviewKey(t *testing.T) {
	got := SVGPreviewKey("ws1", "asset1", "ver1")
	want := "ws1/asset1/versions/ver1/preview.svg"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

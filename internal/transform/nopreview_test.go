package transform

import "testing"

func TestIsNoPreviewThumbnail(t *testing.T) {
	if !IsNoPreviewThumbnail(NoPreviewThumbnailKey, MimeImageJPEG) {
		t.Fatal("sentinel key should be no-preview")
	}
	if !IsNoPreviewThumbnail("any", NoPreviewContentType) {
		t.Fatal("sentinel content type should be no-preview")
	}
	if IsNoPreviewThumbnail("ws/a/thumb.jpg", MimeImageJPEG) {
		t.Fatal("normal thumb must not be no-preview")
	}
}

//go:build integration

package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"damask/server/internal/api"
	th "damask/server/internal/testhelpers"

	"github.com/gofiber/fiber/v3"
)

func TestUploadAndServeSVG_SanitizedPreviewAndAttachmentDownload(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	malicious := []byte(`<?xml version="1.0"?>
<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" onload="alert(1)">
  <script>alert('xss')</script>
  <rect width="20" height="20" fill="green"/>
</svg>`)

	req := th.BuildUploadRequest(t, "evil.svg", malicious, owner.Cookie)
	resp, err := env.App.Test(req, fiber.TestConfig{Timeout: 10000})
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, body)
	}

	var asset api.AssetResponse
	if err := json.NewDecoder(resp.Body).Decode(&asset); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if asset.MimeType != "image/svg+xml" {
		t.Fatalf("mime_type = %q, want image/svg+xml", asset.MimeType)
	}

	// Preview (default /file) must serve the sanitized copy without scripts.
	previewReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/file", nil, owner.Cookie)
	previewResp, err := env.App.Test(previewReq)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	defer previewResp.Body.Close()
	if previewResp.StatusCode != http.StatusOK {
		t.Fatalf("preview status = %d", previewResp.StatusCode)
	}
	previewBody, _ := io.ReadAll(previewResp.Body)
	lower := strings.ToLower(string(previewBody))
	if strings.Contains(lower, "<script") || strings.Contains(lower, "onload=") {
		t.Fatalf("preview still contains unsafe content: %s", previewBody)
	}
	if !strings.Contains(lower, "<rect") {
		t.Fatalf("preview lost safe content: %s", previewBody)
	}

	// Original download uses attachment disposition and keeps the original bytes.
	dlReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/file?download=1", nil, owner.Cookie)
	dlResp, err := env.App.Test(dlReq)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer dlResp.Body.Close()
	if dlResp.StatusCode != http.StatusOK {
		t.Fatalf("download status = %d", dlResp.StatusCode)
	}
	cd := dlResp.Header.Get("Content-Disposition")
	if !strings.Contains(strings.ToLower(cd), "attachment") {
		t.Fatalf("Content-Disposition = %q, want attachment", cd)
	}
	dlBody, _ := io.ReadAll(dlResp.Body)
	if !strings.Contains(string(dlBody), "<script>") {
		t.Fatalf("download should be the unchanged original with script: %s", dlBody)
	}
}

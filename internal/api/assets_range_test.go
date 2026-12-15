//go:build integration

package api_test

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	th "damask/server/internal/testhelpers"
)

func TestGetAssetFile_RangePastEndReturns416(t *testing.T) {
	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "Range", "range416@example.com", "password123")
	asset := th.UploadAsset(t, env, owner.Cookie)

	req := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/file", nil, owner.Cookie)
	req.Header.Set("Range", "bytes="+strconv.FormatInt(asset.Size, 10)+"-")
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("status = %d, want 416; body=%s", resp.StatusCode, body)
	}
	wantCR := "bytes */" + strconv.FormatInt(asset.Size, 10)
	if got := resp.Header.Get("Content-Range"); got != wantCR {
		t.Fatalf("Content-Range = %q, want %q", got, wantCR)
	}
}

func TestGetAssetFile_MalformedRangeIgnoredReturns200(t *testing.T) {
	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "RangeIgnore", "rangeignore@example.com", "password123")
	asset := th.UploadAsset(t, env, owner.Cookie)

	cases := []string{
		"bytes=abc",
		"bytes=-",
		"items=0-5",
	}
	for _, header := range cases {
		t.Run(header, func(t *testing.T) {
			req := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/file", nil, owner.Cookie)
			req.Header.Set("Range", header)
			resp, err := env.App.Test(req)
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200; body=%s", resp.StatusCode, body)
			}
			if got := resp.Header.Get("Content-Range"); got != "" {
				t.Fatalf("Content-Range = %q, want empty", got)
			}
			if int64(len(body)) != asset.Size {
				t.Fatalf("body length = %d, want %d", len(body), asset.Size)
			}
		})
	}
}

func TestGetAssetFile_ValidRangeReturns206(t *testing.T) {
	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "RangeOK", "rangeok@example.com", "password123")
	asset := th.UploadAsset(t, env, owner.Cookie)

	req := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/file", nil, owner.Cookie)
	req.Header.Set("Range", "bytes=0-3")
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206; body=%s", resp.StatusCode, body)
	}
	wantCR := "bytes 0-3/" + strconv.FormatInt(asset.Size, 10)
	if got := resp.Header.Get("Content-Range"); got != wantCR {
		t.Fatalf("Content-Range = %q, want %q", got, wantCR)
	}
	if len(body) != 4 {
		t.Fatalf("body length = %d, want 4", len(body))
	}
}

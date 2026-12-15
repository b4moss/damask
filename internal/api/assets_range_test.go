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

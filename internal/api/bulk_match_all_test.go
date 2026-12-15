//go:build integration

package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"damask/server/internal/api"
	th "damask/server/internal/testhelpers"

	"github.com/gofiber/fiber/v3"
)

// uploadNamedAsset uploads a JPEG with the given filename and returns its ID.
func uploadNamedAsset(t *testing.T, env *th.TestEnv, owner th.AuthResult, name string) string {
	t.Helper()
	req := th.BuildUploadRequest(t, name, th.MakeJPEG(10, 10), owner.Cookie)
	resp, err := env.App.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("upload %s: %v", name, err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload %s: expected 201, got %d", name, resp.StatusCode)
	}
	var a api.AssetResponse
	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		t.Fatalf("decode upload %s: %v", name, err)
	}
	return a.ID
}

func assetTagNames(t *testing.T, env *th.TestEnv, cookie *http.Cookie, assetID string) []string {
	t.Helper()
	req := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+assetID+"/tags", nil, cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("list tags: %v", err)
	}
	var names []string
	_ = json.NewDecoder(resp.Body).Decode(&names)
	return names
}

func TestBulkTag_MatchAll_AppliesToEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	matchA := uploadNamedAsset(t, env, owner, "promo_banner_a.jpg")
	matchB := uploadNamedAsset(t, env, owner, "promo_banner_b.jpg")
	other := uploadNamedAsset(t, env, owner, "unrelated_file.jpg")

	body := `{"match":{"q":"promo"},"tag_name":"campaign"}`
	req := th.AuthRequest(http.MethodPost, "/api/v1/assets/bulk/tag", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	for _, id := range []string{matchA, matchB} {
		names := assetTagNames(t, env, owner.Cookie, id)
		if len(names) != 1 || names[0] != "campaign" {
			t.Errorf("asset %s: expected tag campaign, got %v", id, names)
		}
	}
	otherNames := assetTagNames(t, env, owner.Cookie, other)
	if len(otherNames) != 0 {
		t.Errorf("non-matching asset should stay untagged, got %v", otherNames)
	}
}

func TestBulkTag_MatchAll_RequiresMatchOrAssetIDs(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	body := `{"tag_name":"lonely"}`
	req := th.AuthRequest(http.MethodPost, "/api/v1/assets/bulk/tag", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
}

func TestBulkDelete_MatchAll_DeletesEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	matchA := uploadNamedAsset(t, env, owner, "purge_me_a.jpg")
	matchB := uploadNamedAsset(t, env, owner, "purge_me_b.jpg")
	keep := uploadNamedAsset(t, env, owner, "keep_alive.jpg")

	body := `{"match":{"q":"purge_me"}}`
	req := th.AuthRequest(http.MethodDelete, "/api/v1/assets/bulk", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	for _, id := range []string{matchA, matchB} {
		getReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+id, nil, owner.Cookie)
		getResp, _ := env.App.Test(getReq)
		if getResp.StatusCode != http.StatusNotFound {
			t.Errorf("asset %s: expected 404 after match-all delete, got %d", id, getResp.StatusCode)
		}
	}
	keepReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+keep, nil, owner.Cookie)
	keepResp, _ := env.App.Test(keepReq)
	if keepResp.StatusCode != http.StatusOK {
		t.Errorf("non-matching asset should remain, got %d", keepResp.StatusCode)
	}
}

func TestBulkFolder_MatchAll_MovesEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)
	p := createProject(t, env, owner.Cookie, "MatchAll", "#abcdef")
	folder := createFolder(t, env, owner.Cookie, p.ID, "Inbox", nil)

	matchA := uploadNamedAsset(t, env, owner, "folder_batch_a.jpg")
	matchB := uploadNamedAsset(t, env, owner, "folder_batch_b.jpg")
	other := uploadNamedAsset(t, env, owner, "folder_skip.jpg")

	body := fmt.Sprintf(`{"match":{"q":"folder_batch"},"folder_id":%q}`, folder.ID)
	req := th.AuthRequest(http.MethodPost, "/api/v1/assets/bulk/folder", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	for _, id := range []string{matchA, matchB} {
		getReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+id, nil, owner.Cookie)
		getResp, _ := env.App.Test(getReq)
		var a api.AssetResponse
		_ = json.NewDecoder(getResp.Body).Decode(&a)
		if a.FolderID == nil || *a.FolderID != folder.ID {
			t.Errorf("asset %s: expected folder_id=%s, got %v", id, folder.ID, a.FolderID)
		}
	}
	otherReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+other, nil, owner.Cookie)
	otherResp, _ := env.App.Test(otherReq)
	var otherAsset api.AssetResponse
	_ = json.NewDecoder(otherResp.Body).Decode(&otherAsset)
	if otherAsset.FolderID != nil {
		t.Errorf("non-matching asset should not move, got folder_id=%v", otherAsset.FolderID)
	}
}

func TestBulkProject_MatchAll_AssignsEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)
	p := createProject(t, env, owner.Cookie, "MatchProj", "#123456")

	matchA := uploadNamedAsset(t, env, owner, "proj_match_a.jpg")
	matchB := uploadNamedAsset(t, env, owner, "proj_match_b.jpg")
	other := uploadNamedAsset(t, env, owner, "proj_other.jpg")

	body := fmt.Sprintf(`{"match":{"q":"proj_match"},"project_id":%q}`, p.ID)
	req := th.AuthRequest(http.MethodPost, "/api/v1/assets/bulk/project", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	for _, id := range []string{matchA, matchB} {
		getReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+id, nil, owner.Cookie)
		getResp, _ := env.App.Test(getReq)
		var a api.AssetResponse
		_ = json.NewDecoder(getResp.Body).Decode(&a)
		if a.ProjectID == nil || *a.ProjectID != p.ID {
			t.Errorf("asset %s: expected project_id=%s, got %v", id, p.ID, a.ProjectID)
		}
	}
	otherReq := th.AuthRequest(http.MethodGet, "/api/v1/assets/"+other, nil, owner.Cookie)
	otherResp, _ := env.App.Test(otherReq)
	var otherAsset api.AssetResponse
	_ = json.NewDecoder(otherResp.Body).Decode(&otherAsset)
	if otherAsset.ProjectID != nil {
		t.Errorf("non-matching asset should stay unassigned, got %v", otherAsset.ProjectID)
	}
}

func TestListAssets_IncludesTotalMatchingCount(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	for _, name := range []string{"count_me_1.jpg", "count_me_2.jpg", "count_me_3.jpg", "ignore_me.jpg"} {
		uploadNamedAsset(t, env, owner, name)
	}

	req := th.AuthRequest(http.MethodGet, "/api/v1/assets?q=count_me&limit=2", nil, owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var result api.AssetListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(result.Assets) != 2 {
		t.Fatalf("expected page size 2, got %d", len(result.Assets))
	}
	if result.Total == nil || *result.Total != 3 {
		t.Fatalf("expected total=3 matching assets, got %v", result.Total)
	}
}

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

func TestBulkFields_MatchAll_AppliesToEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)
	def := createFieldDef(t, env, owner.Cookie, "asset", "Campaign", "campaign", "text", nil)

	matchA := uploadNamedAsset(t, env, owner, "fields_match_a.jpg")
	matchB := uploadNamedAsset(t, env, owner, "fields_match_b.jpg")
	other := uploadNamedAsset(t, env, owner, "fields_other.jpg")

	body := fmt.Sprintf(
		`{"match":{"q":"fields_match"},"values":[{"field_id":%q,"value":"Nike"}]}`,
		def.ID,
	)
	req := th.AuthRequest(http.MethodPatch, "/api/v1/assets/bulk/fields", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var result api.BulkPatchAssetFieldsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result.Updated != 2 {
		t.Fatalf("expected updated=2, got %d", result.Updated)
	}

	for _, id := range []string{matchA, matchB} {
		getResp, _ := env.App.Test(th.AuthRequest(http.MethodGet, "/api/v1/assets/"+id+"/fields", nil, owner.Cookie))
		var fields api.GetAssetFieldsResponse
		_ = json.NewDecoder(getResp.Body).Decode(&fields)
		if len(fields.Fields) != 1 || fields.Fields[0].Value != "Nike" {
			t.Errorf("asset %s: expected Campaign=Nike, got %#v", id, fields.Fields)
		}
	}
	otherResp, _ := env.App.Test(th.AuthRequest(http.MethodGet, "/api/v1/assets/"+other+"/fields", nil, owner.Cookie))
	var otherFields api.GetAssetFieldsResponse
	_ = json.NewDecoder(otherResp.Body).Decode(&otherFields)
	if len(otherFields.Fields) != 0 {
		t.Errorf("non-matching asset should stay unset, got %#v", otherFields.Fields)
	}
}

func TestBulkWorkflow_MatchAll_TriggersEveryMatchingAsset(t *testing.T) {
	env, owner := th.SetupWithOwner(t)

	uploadNamedAsset(t, env, owner, "wf_match_a.jpg")
	uploadNamedAsset(t, env, owner, "wf_match_b.jpg")
	uploadNamedAsset(t, env, owner, "wf_other.jpg")

	createBody := `{"name":"Match All Manual","description":"","graph":"{\"nodes\":[{\"id\":\"n1\",\"type\":\"trigger.manual\",\"config\":{},\"position\":{\"x\":0,\"y\":0}}],\"edges\":[]}"}`
	createReq := th.AuthRequest(http.MethodPost, "/api/v1/workflows", strings.NewReader(createBody), owner.Cookie)
	createResp, err := env.App.Test(createReq)
	if err != nil {
		t.Fatalf("create workflow: %v", err)
	}
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create workflow: expected 201, got %d", createResp.StatusCode)
	}
	var wf api.WorkflowResponse
	if err := json.NewDecoder(createResp.Body).Decode(&wf); err != nil {
		t.Fatalf("decode workflow: %v", err)
	}

	body := `{"match":{"q":"wf_match"}}`
	req := th.AuthRequest(http.MethodPost, "/api/v1/workflows/"+wf.ID+"/runs/bulk", strings.NewReader(body), owner.Cookie)
	resp, err := env.App.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("bulk run: %v", err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", resp.StatusCode)
	}
	var result api.BulkManualRunResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode bulk run: %v", err)
	}
	if result.Count != 2 {
		t.Fatalf("expected 2 runs for matching assets, got count=%d run_ids=%v", result.Count, result.RunIDs)
	}
}

func TestBulkTag_MatchAll_DoesNotTouchOtherWorkspace(t *testing.T) {
	env, ownerA := th.SetupWithOwner(t)
	ownerB := th.Register(t, env, "Owner B", "owner-b@test.com", "password123")

	matchA := uploadNamedAsset(t, env, ownerA, "iso_match_a.jpg")
	matchB := uploadNamedAsset(t, env, ownerA, "iso_match_b.jpg")
	otherWS := uploadNamedAsset(t, env, ownerB, "iso_match_c.jpg")

	body := `{"match":{"q":"iso_match"},"tag_name":"isolated"}`
	req := th.AuthRequest(http.MethodPost, "/api/v1/assets/bulk/tag", strings.NewReader(body), ownerA.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	for _, id := range []string{matchA, matchB} {
		names := assetTagNames(t, env, ownerA.Cookie, id)
		if len(names) != 1 || names[0] != "isolated" {
			t.Errorf("workspace A asset %s: expected tag isolated, got %v", id, names)
		}
	}
	otherNames := assetTagNames(t, env, ownerB.Cookie, otherWS)
	if len(otherNames) != 0 {
		t.Errorf("workspace B asset must stay untagged, got %v", otherNames)
	}
}

package jobs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"damask/server/internal/jobs"
	th "damask/server/internal/testhelpers"
	"damask/server/internal/transform"
)

type audioAssetRef struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	MimeType    string `json:"mime_type"`
}

func readSampleAudio(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join("..", "transform", "testdata", "sample_audio_loud.mp3")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read sample audio: %v", err)
	}
	return data
}

func uploadAudio(t *testing.T, env *th.TestEnv, cookie *http.Cookie) audioAssetRef {
	t.Helper()
	req := th.BuildUploadRequest(t, "sample.mp3", readSampleAudio(t), cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("upload audio: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload audio: expected 201, got %d", resp.StatusCode)
	}
	var asset audioAssetRef
	if err := json.NewDecoder(resp.Body).Decode(&asset); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	return asset
}

func insertAudioVariantForThumbTest(
	t *testing.T,
	env *th.TestEnv,
	workspaceID, assetID string,
	audio []byte,
) (variantID, storageKey string) {
	t.Helper()
	ctx := context.Background()

	var versionID string
	row := env.Database.QueryRowContext(ctx,
		`SELECT id FROM asset_versions WHERE asset_id = ? AND is_current = 1 LIMIT 1`, assetID)
	if err := row.Scan(&versionID); err != nil {
		t.Fatalf("resolve version: %v", err)
	}

	variantID = "audio-thumb-variant-id"
	storageKey = fmt.Sprintf("%s/%s/variants/%s.mp3", workspaceID, assetID, variantID)
	if err := env.Storage.Put(t.Context(), storageKey, bytes.NewReader(audio)); err != nil {
		t.Fatalf("put audio variant: %v", err)
	}

	_, err := env.Database.ExecContext(ctx, `
		INSERT INTO variants (id, workspace_id, asset_version_id, type, storage_key, transform_params, size)
		VALUES (?, ?, ?, 'transcode_audio', ?, '{"format":"mp3"}', ?)
	`, variantID, workspaceID, versionID, storageKey, len(audio))
	if err != nil {
		t.Fatalf("insert variant: %v", err)
	}
	return variantID, storageKey
}

func requireAudioPeaksFixture(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(filepath.Join("..", "transform", "testdata", "sample_audio_loud.mp3")); err != nil {
		t.Skip("sample audio fixture missing")
	}
	if !transform.NewTransformer().FFmpegAvailable() {
		t.Skip("ffmpeg not available")
	}
}

func TestVersionThumbnailJobStoresWaveformPeaks(t *testing.T) {
	requireAudioPeaksFixture(t)

	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "Alice", "alice-peaks@example.com", "password123")
	asset := uploadAudio(t, env, owner.Cookie)
	th.DrainJobs(t, env)

	var peaksKey *string
	err := env.Database.QueryRow(
		`SELECT waveform_peaks_key FROM asset_versions WHERE asset_id = ? AND is_current = 1`,
		asset.ID,
	).Scan(&peaksKey)
	if err != nil {
		t.Fatalf("query waveform_peaks_key: %v", err)
	}
	if peaksKey == nil || *peaksKey == "" {
		t.Fatal("expected waveform_peaks_key to be set after version thumbnail job")
	}

	rc, err := env.Storage.Get(t.Context(), *peaksKey)
	if err != nil {
		t.Fatalf("get peaks object: %v", err)
	}
	defer rc.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(rc); err != nil {
		t.Fatalf("read peaks: %v", err)
	}
	peaks, err := transform.DecodeWaveformPeaksJSON(buf.Bytes())
	if err != nil {
		t.Fatalf("decode peaks: %v", err)
	}
	if len(peaks) < 32 {
		t.Fatalf("expected stored peaks, got %d", len(peaks))
	}
}

func TestVariantThumbnailJobStoresWaveformPeaks(t *testing.T) {
	requireAudioPeaksFixture(t)

	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "Bob", "bob-peaks@example.com", "password123")
	asset := uploadAudio(t, env, owner.Cookie)
	th.DrainJobs(t, env)

	audio := readSampleAudio(t)
	variantID, storageKey := insertAudioVariantForThumbTest(t, env, owner.WorkspaceID, asset.ID, audio)

	payload, _ := json.Marshal(jobs.VariantThumbnailJobPayload{
		VariantID:   variantID,
		WorkspaceID: owner.WorkspaceID,
		AssetID:     asset.ID,
		StorageKey:  storageKey,
		MimeType:    "audio/mpeg",
	})
	_, err := env.Database.ExecContext(
		context.Background(),
		`INSERT INTO jobs (id, workspace_id, type, payload, status) VALUES (?, ?, 'generate_variant_thumbnail', ?, 'pending')`,
		"audio-peaks-thumb-job",
		owner.WorkspaceID,
		string(payload),
	)
	if err != nil {
		t.Fatalf("insert job: %v", err)
	}
	th.DrainJobs(t, env)

	var peaksKey *string
	err = env.Database.QueryRow(`SELECT waveform_peaks_key FROM variants WHERE id = ?`, variantID).Scan(&peaksKey)
	if err != nil {
		t.Fatalf("query variant waveform_peaks_key: %v", err)
	}
	if peaksKey == nil || *peaksKey == "" {
		t.Fatal("expected waveform_peaks_key to be set after variant thumbnail job")
	}
}

func TestGetAssetWaveformEndpoint(t *testing.T) {
	requireAudioPeaksFixture(t)

	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "Carol", "carol-peaks@example.com", "password123")
	asset := uploadAudio(t, env, owner.Cookie)
	th.DrainJobs(t, env)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/waveform", nil)
	req.AddCookie(owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("waveform request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body struct {
		Peaks []float64 `json:"peaks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Peaks) < 32 {
		t.Fatalf("expected peaks in response, got %d", len(body.Peaks))
	}
}

func TestGetAssetWaveformEndpoint_NotReady(t *testing.T) {
	env := th.SetupTestApp(t)
	owner := th.Register(t, env, "Dan", "dan-peaks@example.com", "password123")
	asset := th.UploadAsset(t, env, owner.Cookie)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/assets/"+asset.ID+"/waveform", nil)
	req.AddCookie(owner.Cookie)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatalf("waveform request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 for non-audio / missing peaks", resp.StatusCode)
	}
}

package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"damask/server/internal/testutil"
	"damask/server/internal/transform"
)

func TestListOCRLanguagesEndpointOffersJpnEng(t *testing.T) {
	if !transform.TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	langs, err := transform.ListOCRLanguages(t.Context())
	if err != nil {
		t.Skipf("list langs: %v", err)
	}
	hasEng, hasJpn := false, false
	for _, code := range langs {
		if code == "eng" {
			hasEng = true
		}
		if code == "jpn" {
			hasJpn = true
		}
	}
	if !hasEng || !hasJpn {
		t.Skip("eng and jpn language data not both installed")
	}

	env := testutil.NewTestEnv(t)
	token := env.MintToken(t, "usr_1", "ws_1")
	req := testutil.BearerRequest(http.MethodGet, "/api/v1/workflows/ocr-languages", nil, token)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	testutil.AssertStatus(t, resp, http.StatusOK)

	var body struct {
		Available bool `json:"available"`
		Languages []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"languages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Available {
		t.Fatal("expected available=true")
	}
	found := false
	for _, lang := range body.Languages {
		if lang.Code == "jpn+eng" {
			found = true
			if lang.Name != "Japanese + English" {
				t.Fatalf("jpn+eng name: got %q", lang.Name)
			}
		}
	}
	if !found {
		t.Fatal(`expected endpoint to offer "jpn+eng"`)
	}
}

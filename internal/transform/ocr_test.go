package transform

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTesseractAvailableDoesNotPanic(_ *testing.T) {
	_ = TesseractAvailable()
}

func TestRunOCRRejectsUnsupportedFormat(t *testing.T) {
	_, err := RunOCR(context.Background(), []byte("fake"), OCRParams{OutputFormat: "pdf"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunOCRSkipsWhenUnavailable(t *testing.T) {
	if TesseractAvailable() {
		t.Skip("tesseract present")
	}
	_, err := RunOCR(context.Background(), []byte("fake"), OCRParams{})
	if err == nil {
		t.Fatal("expected error when tesseract is unavailable")
	}
}

func TestStripHTMLTagsRemovesTags(t *testing.T) {
	got := stripHTMLTags(`<html><body><p>Hello <strong>world</strong></p></body></html>`)
	if !strings.Contains(got, "Hello") || !strings.Contains(got, "world") {
		t.Fatalf("missing text: %q", got)
	}
	if strings.Contains(got, "<") || strings.Contains(got, ">") {
		t.Fatalf("tags not removed: %q", got)
	}
}

func TestStripHTMLTagsCollapsesWhitespace(t *testing.T) {
	got := stripHTMLTags("<p>foo</p>\n\t  <p>bar</p>")
	if got != "foo bar" {
		t.Fatalf("got %q", got)
	}
}

func installedOCRLangSet(t *testing.T) map[string]bool {
	t.Helper()
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	langs, err := ListOCRLanguages(context.Background())
	if err != nil {
		t.Fatalf("ListOCRLanguages: %v", err)
	}
	set := make(map[string]bool, len(langs))
	for _, lang := range langs {
		set[lang] = true
	}
	return set
}

func hasInstalledBaseLang(t *testing.T, code string) bool {
	t.Helper()
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	// ListOCRLanguages may include combinations; probe via a dedicated list
	// of installed packs by checking whether the code appears as a single token.
	langs, err := ListOCRLanguages(context.Background())
	if err != nil {
		t.Fatalf("ListOCRLanguages: %v", err)
	}
	for _, lang := range langs {
		if lang == code {
			return true
		}
	}
	return false
}

func TestListOCRLanguagesIncludesJpnEngCombination(t *testing.T) {
	set := installedOCRLangSet(t)
	if !set["eng"] || !set["jpn"] {
		t.Skip("eng and jpn language data not both installed")
	}
	if !set["jpn+eng"] {
		t.Fatal(`expected selectable combination "jpn+eng" when eng and jpn are installed`)
	}
}

func TestListOCRLanguagesIncludesJpnAndJpnVert(t *testing.T) {
	set := installedOCRLangSet(t)
	if !hasInstalledBaseLang(t, "jpn") {
		t.Skip("jpn language data not installed")
	}
	if !set["jpn"] {
		t.Fatal(`expected "jpn" in language list`)
	}
	if !hasInstalledBaseLang(t, "jpn_vert") {
		t.Skip("jpn_vert language data not installed")
	}
	if !set["jpn_vert"] {
		t.Fatal(`expected "jpn_vert" in language list`)
	}
}

func TestRunOCRRejectsUnsupportedLanguageCode(t *testing.T) {
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	// Minimal valid PNG (1x1 white) so validation runs before image concerns.
	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde, 0x00, 0x00, 0x00,
		0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xff, 0xff, 0x3f,
		0x00, 0x05, 0xfe, 0x02, 0xfe, 0xdc, 0xcc, 0x59, 0xe7, 0x00, 0x00, 0x00,
		0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	_, err := RunOCR(context.Background(), png, OCRParams{Lang: "not_a_real_lang_xyz"})
	if err == nil {
		t.Fatal("expected error for unsupported language")
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "unsupported") && !strings.Contains(msg, "invalid") {
		t.Fatalf("want validation error mentioning unsupported/invalid, got %v", err)
	}
}

func TestRunOCRRejectsArbitraryLangInjection(t *testing.T) {
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde, 0x00, 0x00, 0x00,
		0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xff, 0xff, 0x3f,
		0x00, 0x05, 0xfe, 0x02, 0xfe, 0xdc, 0xcc, 0x59, 0xe7, 0x00, 0x00, 0x00,
		0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	for _, lang := range []string{"eng;id", "eng -c foo=1", "../eng", "eng+"} {
		_, err := RunOCR(context.Background(), png, OCRParams{Lang: lang})
		if err == nil {
			t.Fatalf("expected error for lang %q", lang)
		}
		msg := strings.ToLower(err.Error())
		if !strings.Contains(msg, "unsupported") && !strings.Contains(msg, "invalid") {
			t.Fatalf("lang %q: want validation error, got %v", lang, err)
		}
	}
}

func TestRunOCRJapaneseRecognizesExpectedString(t *testing.T) {
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	if !hasInstalledBaseLang(t, "jpn") {
		t.Skip("jpn language data not installed")
	}

	imagePath := filepath.Join("testdata", "japanese_ocr_sample.png")
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	result, err := RunOCR(context.Background(), imageData, OCRParams{Lang: "jpn", OutputFormat: "txt"})
	if err != nil {
		t.Fatalf("RunOCR: %v", err)
	}
	const want = "日本語"
	if !strings.Contains(result.PlainText, want) {
		t.Fatalf("expected OCR text to contain %q, got %q", want, result.PlainText)
	}
}

func TestValidateOCRLang(t *testing.T) {
	installed := []string{"eng", "jpn", "jpn_vert"}

	got, err := ValidateOCRLang("jpn+eng", installed)
	if err != nil {
		t.Fatalf("jpn+eng: %v", err)
	}
	if got != "jpn+eng" {
		t.Fatalf("got %q", got)
	}

	got, err = ValidateOCRLang("", installed)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	if got != "eng" {
		t.Fatalf("empty default: got %q", got)
	}

	for _, lang := range []string{"unknown", "eng+unknown", "jpn+", "+eng", "eng;rm", "ENG"} {
		if _, err := ValidateOCRLang(lang, installed); err == nil {
			t.Fatalf("expected error for %q", lang)
		}
	}
}

func TestExpandOCRLanguageOptionsAddsEngCombinations(t *testing.T) {
	got := expandOCRLanguageOptions([]string{"eng", "jpn", "jpn_vert"})
	set := make(map[string]bool, len(got))
	for _, lang := range got {
		set[lang] = true
	}
	for _, want := range []string{"eng", "jpn", "jpn_vert", "jpn+eng", "jpn_vert+eng"} {
		if !set[want] {
			t.Fatalf("missing %q in %v", want, got)
		}
	}
}

func TestRunOCRJapaneseEngCombinationRecognizesExpectedString(t *testing.T) {
	if !TesseractAvailable() {
		t.Skip("tesseract not available")
	}
	if !hasInstalledBaseLang(t, "jpn") || !hasInstalledBaseLang(t, "eng") {
		t.Skip("jpn and eng language data not both installed")
	}

	imagePath := filepath.Join("testdata", "japanese_ocr_sample.png")
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	result, err := RunOCR(context.Background(), imageData, OCRParams{Lang: "jpn+eng", OutputFormat: "txt"})
	if err != nil {
		t.Fatalf("RunOCR: %v", err)
	}
	const want = "日本語"
	if !strings.Contains(result.PlainText, want) {
		t.Fatalf("expected OCR text to contain %q, got %q", want, result.PlainText)
	}
}

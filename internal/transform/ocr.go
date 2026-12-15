package transform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type OCRParams struct {
	Lang         string
	OutputFormat string
}

type OCRResult struct {
	PlainText   string
	FileContent []byte
	ContentType string
	Extension   string
}

func TesseractAvailable() bool {
	_, err := exec.LookPath("tesseract")
	return err == nil
}

// ocrLangCodePattern matches a single Tesseract language pack code
// (e.g. "eng", "jpn_vert", "chi_sim"). Combinations use '+' between codes.
var ocrLangCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ListInstalledOCRLanguages returns the language packs reported by
// `tesseract --list-langs`, excluding the "osd" entry. Unlike
// ListOCRLanguages, this does not add combination values such as "jpn+eng".
func ListInstalledOCRLanguages(ctx context.Context) ([]string, error) {
	if !TesseractAvailable() {
		return nil, errors.New("ocr: tesseract not available")
	}

	cmd := exec.CommandContext(ctx, "tesseract", "--list-langs")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ocr: list langs: %w (stderr: %s)", err, strings.TrimSpace(stderr.String()))
	}

	lines := strings.Split(stdout.String(), "\n")
	langs := make([]string, 0, len(lines))
	for _, line := range lines[1:] { // first line is a header, not a language
		line = strings.TrimSpace(line)
		if line == "" || line == "osd" {
			continue
		}
		langs = append(langs, line)
	}
	return langs, nil
}

// expandOCRLanguageOptions returns installed packs plus safe combinations
// with English (e.g. "jpn+eng") when eng is installed. Combinations are only
// built from installed pack codes joined with '+'.
func expandOCRLanguageOptions(installed []string) []string {
	set := make(map[string]bool, len(installed))
	out := make([]string, 0, len(installed)*2)
	for _, lang := range installed {
		if set[lang] {
			continue
		}
		set[lang] = true
		out = append(out, lang)
	}
	if !set["eng"] {
		return out
	}
	for _, lang := range installed {
		if lang == "eng" {
			continue
		}
		combo := lang + "+eng"
		if set[combo] {
			continue
		}
		set[combo] = true
		out = append(out, combo)
	}
	return out
}

// ListOCRLanguages returns the Tesseract language codes actually installed
// on this host (e.g. "eng", "fra"), plus selectable combinations with English
// such as "jpn+eng" when both packs are present. The "osd" entry
// (orientation/script detection data, not a real language) is filtered out.
func ListOCRLanguages(ctx context.Context) ([]string, error) {
	installed, err := ListInstalledOCRLanguages(ctx)
	if err != nil {
		return nil, err
	}
	return expandOCRLanguageOptions(installed), nil
}

// ValidateOCRLang checks that lang is empty (defaults to "eng") or a '+'
// joined list of installed Tesseract language pack codes. It rejects arbitrary
// strings so values passed to the tesseract CLI are never free-form user input.
func ValidateOCRLang(lang string, installed []string) (string, error) {
	lang = strings.TrimSpace(lang)
	if lang == "" {
		return "eng", nil
	}
	installedSet := make(map[string]bool, len(installed))
	for _, code := range installed {
		installedSet[code] = true
	}
	parts := strings.Split(lang, "+")
	if len(parts) == 0 {
		return "", fmt.Errorf("ocr: invalid language %q", lang)
	}
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || !ocrLangCodePattern.MatchString(part) {
			return "", fmt.Errorf("ocr: invalid language %q", lang)
		}
		if !installedSet[part] {
			return "", fmt.Errorf("ocr: unsupported language %q", lang)
		}
		normalized = append(normalized, part)
	}
	return strings.Join(normalized, "+"), nil
}

var SupportedOCRMIMEs = map[string]bool{
	"image/bmp":   true,
	MimeImageJPEG: true,
	MimeImagePNG:  true,
	"image/tiff":  true,
	MimeImageWebP: true,
}

func RunOCR(ctx context.Context, imageData []byte, p OCRParams) (*OCRResult, error) {
	if p.OutputFormat == "" {
		p.OutputFormat = "txt"
	}
	if p.OutputFormat != "txt" && p.OutputFormat != "hocr" {
		return nil, fmt.Errorf("ocr: unsupported output format %q", p.OutputFormat)
	}

	installed, err := ListInstalledOCRLanguages(ctx)
	if err != nil {
		return nil, err
	}
	resolvedLang, err := ValidateOCRLang(p.Lang, installed)
	if err != nil {
		return nil, err
	}
	p.Lang = resolvedLang

	tmpIn, err := os.CreateTemp("", "damask-ocr-*")
	if err != nil {
		return nil, fmt.Errorf("ocr: create temp file: %w", err)
	}
	defer os.Remove(tmpIn.Name())

	if _, err = tmpIn.Write(imageData); err != nil {
		_ = tmpIn.Close()
		return nil, fmt.Errorf("ocr: write temp file: %w", err)
	}
	if err = tmpIn.Close(); err != nil {
		return nil, fmt.Errorf("ocr: close temp file: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "tesseract", tmpIn.Name(), "stdout", "-l", p.Lang, p.OutputFormat) //nolint:gosec,golines // lang is validated against installed packs only
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("ocr: tesseract: %w (stderr: %s)", err, strings.TrimSpace(stderr.String()))
	}

	fileBytes := stdout.Bytes()
	plainText := strings.TrimSpace(string(fileBytes))
	contentType := "text/plain; charset=utf-8"
	extension := ".txt"
	if p.OutputFormat == "hocr" {
		plainText = stripHTMLTags(string(fileBytes))
		contentType = "text/html; charset=utf-8"
		extension = ".hocr"
	}

	return &OCRResult{
		PlainText:   plainText,
		FileContent: fileBytes,
		ContentType: contentType,
		Extension:   extension,
	}, nil
}

func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

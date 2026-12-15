package api

import "testing"

func TestOCRLangNameJapaneseVertical(t *testing.T) {
	if got := ocrLangName("jpn_vert"); got != "Japanese (vertical)" {
		t.Fatalf("jpn_vert name: got %q", got)
	}
}

func TestOCRLangNameCombination(t *testing.T) {
	if got := ocrLangName("jpn+eng"); got != "Japanese + English" {
		t.Fatalf("jpn+eng name: got %q", got)
	}
}

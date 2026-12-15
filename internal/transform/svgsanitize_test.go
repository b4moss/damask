package transform

import (
	"strings"
	"testing"
)

func TestSanitizeSVG_RemovesScriptsAndHandlers(t *testing.T) {
	input := `<?xml version="1.0"?>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"
     width="100" height="100" onload="alert(1)">
  <script type="text/javascript">alert('xss')</script>
  <rect width="100" height="100" fill="red" onclick="steal()"/>
  <image href="https://evil.example/track.png" width="10" height="10"/>
  <use xlink:href="https://evil.example/payload.svg#x"/>
  <a href="javascript:alert(2)"><text y="20">click</text></a>
  <circle cx="50" cy="50" r="10" fill="blue"/>
</svg>`

	out, err := SanitizeSVG([]byte(input))
	if err != nil {
		t.Fatalf("SanitizeSVG: %v", err)
	}
	got := string(out)

	for _, banned := range []string{
		"<script",
		"onload=",
		"onclick=",
		"javascript:",
		"https://evil.example",
		"alert(",
	} {
		if strings.Contains(strings.ToLower(got), strings.ToLower(banned)) {
			t.Errorf("sanitized SVG still contains %q:\n%s", banned, got)
		}
	}
	if !strings.Contains(got, "<circle") {
		t.Errorf("expected safe visual element to remain:\n%s", got)
	}
	if !strings.Contains(got, `fill="blue"`) && !strings.Contains(got, `fill="blue"`) {
		// fill may be rewritten; ensure circle survived with blue fill attribute somewhere
		if !strings.Contains(got, "blue") {
			t.Errorf("expected circle fill to remain:\n%s", got)
		}
	}
}

func TestSanitizeSVG_PreservesSafeSVG(t *testing.T) {
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
  <rect x="1" y="1" width="8" height="8" fill="#0a0"/>
</svg>`)
	out, err := SanitizeSVG(input)
	if err != nil {
		t.Fatalf("SanitizeSVG: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, "<rect") {
		t.Fatalf("safe rect removed: %s", got)
	}
	if !strings.Contains(got, "viewBox") {
		t.Fatalf("viewBox removed: %s", got)
	}
}

func TestSanitizeSVG_RejectsNonSVG(t *testing.T) {
	_, err := SanitizeSVG([]byte(`<?xml version="1.0"?><root/>`))
	if err == nil {
		t.Fatal("expected error for non-SVG XML")
	}
}

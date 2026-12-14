package transform

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// SanitizeSVG returns a copy of svgBytes with scripts, event handlers, and
// external references removed. The original bytes are never modified.
//
// This is a purpose-built SVG XML sanitizer (DOMPurify-equivalent for server
// ingest). bluemonday is HTML-oriented and its SVG coverage is incomplete for
// DAM preview use; a focused allowlist keeps visual elements while stripping
// the XSS surfaces that matter when SVG is shown inline.
func SanitizeSVG(svgBytes []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(svgBytes))
	decoder.Strict = false

	var out bytes.Buffer
	encoder := xml.NewEncoder(&out)

	foundSVG := false
	skipDepth := 0

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse svg: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(localName(t.Name))
			if skipDepth > 0 {
				skipDepth++
				continue
			}
			if isForbiddenSVGElement(name) {
				skipDepth = 1
				continue
			}
			if name == "svg" {
				foundSVG = true
			}
			clean := xml.StartElement{
				Name: t.Name,
				Attr: sanitizeSVGAttrs(t.Attr),
			}
			if err := encoder.EncodeToken(clean); err != nil {
				return nil, err
			}
		case xml.EndElement:
			if skipDepth > 0 {
				skipDepth--
				continue
			}
			if err := encoder.EncodeToken(t); err != nil {
				return nil, err
			}
		case xml.CharData, xml.Comment, xml.ProcInst, xml.Directive:
			if skipDepth > 0 {
				continue
			}
			if err := encoder.EncodeToken(t); err != nil {
				return nil, err
			}
		}
	}

	if !foundSVG {
		return nil, fmt.Errorf("not an svg document")
	}
	if err := encoder.Flush(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func localName(n xml.Name) string {
	if n.Local != "" {
		return n.Local
	}
	return n.Space
}

func isForbiddenSVGElement(name string) bool {
	switch name {
	case "script", "foreignobject", "iframe", "embed", "object", "handler", "set":
		return true
	}
	return false
}

func sanitizeSVGAttrs(attrs []xml.Attr) []xml.Attr {
	out := make([]xml.Attr, 0, len(attrs))
	for _, a := range attrs {
		an := strings.ToLower(localName(a.Name))
		if strings.HasPrefix(an, "on") {
			continue
		}
		if isURLAttr(a.Name) && isDangerousURL(a.Value) {
			continue
		}
		if an == "style" && styleLooksDangerous(a.Value) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func isURLAttr(name xml.Name) bool {
	local := strings.ToLower(name.Local)
	switch local {
	case "href", "src", "data", "action", "formaction":
		return true
	}
	return false
}

func isDangerousURL(v string) bool {
	val := strings.TrimSpace(strings.ToLower(v))
	switch {
	case strings.HasPrefix(val, "javascript:"):
		return true
	case strings.HasPrefix(val, "data:text/html"):
		return true
	case strings.HasPrefix(val, "http://"), strings.HasPrefix(val, "https://"), strings.HasPrefix(val, "//"):
		return true
	}
	return false
}

func styleLooksDangerous(v string) bool {
	lower := strings.ToLower(v)
	return strings.Contains(lower, "expression(") ||
		strings.Contains(lower, "javascript:") ||
		strings.Contains(lower, "url(http") ||
		strings.Contains(lower, "url('http") ||
		strings.Contains(lower, `url("http`)
}

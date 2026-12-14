package transform

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const sniffFirstBytes = 512

const (
	FormatJPEG = "jpeg"
	FormatMP4  = "mp4"
	FormatPNG  = "png"
	FormatWebM = "webm"
	FormatWebP = "webp"
)

const (
	MimeImageGIF               = "image/gif"
	MimeImageJPEG              = "image/jpeg"
	MimeImagePNG               = "image/png"
	MimeImagePSD               = "image/vnd.adobe.photoshop"
	MimeImageSVG               = "image/svg+xml"
	MimeImageWebP              = "image/webp"
	MimeVideoMP4               = "video/mp4"
	MimeVideoWebM              = "video/webm"
	MimeTextPlain              = "text/plain"
	MimeTextHTML               = "text/html"
	MimeTextXML                = "text/xml"
	MimeApplicationOctetStream = "application/octet-stream"
)

// DetectMimeType sniffs the MIME type of the file at filePath.
// When content sniffing returns a generic type (zip, octet-stream, plain text),
// it falls back to extension-based lookup to correctly identify OOXML/ODF formats
// that are zip-based and would otherwise be misidentified.
// SVG is detected when the extension is .svg (including XML-prolog files that
// sniff as text/xml) or when the sniffed content contains an <svg token.
func DetectMimeType(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sniff := make([]byte, sniffFirstBytes)
	n, _ := f.Read(sniff)
	head := sniff[:n]
	mimeType := stripMimeParams(http.DetectContentType(head))
	ext := strings.ToLower(filepath.Ext(filePath))

	if looksLikeSVG(head) || (ext == ".svg" && isXMLMime(mimeType)) {
		return MimeImageSVG, nil
	}

	if isGenericMime(mimeType) {
		if ext != "" {
			if byExt := stripMimeParams(mime.TypeByExtension(ext)); byExt != "" {
				return byExt, nil
			}
		}
	}

	return mimeType, nil
}

func looksLikeSVG(head []byte) bool {
	lower := strings.ToLower(string(head))
	return strings.Contains(lower, "<svg")
}

func isXMLMime(ct string) bool {
	switch ct {
	case MimeTextXML, "application/xml", MimeTextHTML, MimeTextPlain:
		return true
	}
	return false
}

// IsSVGMime reports whether mime is image/svg+xml.
func IsSVGMime(mimeType string) bool {
	return mimeType == MimeImageSVG
}

// IsPhotoshopMime reports whether mime is an Adobe Photoshop image type.
func IsPhotoshopMime(mimeType string) bool {
	switch mimeType {
	case MimeImagePSD, "image/x-photoshop", "image/psd", "application/x-photoshop", "application/photoshop":
		return true
	}
	return false
}

// NeedsMagickRaster reports whether thumbnails should go through ImageMagick
// instead of Go's image decoder (SVG, PSD, and similar).
func NeedsMagickRaster(mimeType string) bool {
	return IsSVGMime(mimeType) || IsPhotoshopMime(mimeType)
}

func stripMimeParams(ct string) string {
	if before, _, ok := strings.Cut(ct, ";"); ok {
		return strings.TrimSpace(before)
	}
	return ct
}

func isGenericMime(ct string) bool {
	switch ct {
	case "application/zip", "application/octet-stream", "text/plain", MimeTextXML, "application/xml":
		return true
	}
	return false
}

// IsImageMime reports whether mime is an image/* type.
func IsImageMime(mime string) bool {
	return strings.HasPrefix(mime, "image/")
}

// IsVideoMime reports whether mime is a video/* type.
func IsVideoMime(mime string) bool {
	return strings.HasPrefix(mime, "video/")
}

// IsAudioMime reports whether mime is an audio/* type.
func IsAudioMime(mime string) bool {
	return strings.HasPrefix(mime, "audio/")
}

// IsPdfMime reports whether mime is application/pdf.
func IsPdfMime(mime string) bool {
	return mime == "application/pdf"
}

// IsAutoTaggable reports whether mime is eligible for AI auto-tagging.
func IsAutoTaggable(mime string) bool {
	return IsImageMime(mime) || IsVideoMime(mime) || IsPdfMime(mime) || IsAudioMime(mime)
}

// IsTextMime reports whether mime is text/*.
func IsTextMime(mime string) bool {
	return strings.HasPrefix(mime, "text/") || mime == "application/x-subrip"
}

// IsFontMime reports whether mime is a font/* type.
func IsFontMime(mime string) bool {
	return strings.HasPrefix(mime, "font/")
}

// IsDocumentMime reports whether mime is an office document type handled by LibreOffice.
func IsDocumentMime(mime string) bool {
	switch mime {
	case
		"application/vnd.oasis.opendocument.presentation",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/vnd.oasis.opendocument.text",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/rtf",
		"text/html",
		"application/vnd.oasis.opendocument.spreadsheet",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"text/csv":
		return true
	}
	return false
}

// MimeToExt returns a file extension (with leading dot) for the given MIME type.
// Returns ".bin" if no extension is known.
func MimeToExt(ct string) string {
	ms, err := mime.ExtensionsByType(ct)
	if err == nil && len(ms) > 0 {
		return ms[0]
	}
	return ".bin"
}

// FormatExtension maps a format name to a file extension.
func FormatExtension(format string) string {
	switch strings.ToLower(format) {
	case FormatWebM:
		return ".webm"
	case FormatMP4:
		return ".mp4"
	case FormatPNG:
		return ".png"
	case FormatWebP:
		return ".webp"
	case "tiff":
		return ".tiff"
	default:
		return ".jpg"
	}
}

func FormatVideoMimeType(format string) string {
	if format == FormatWebM {
		return MimeVideoWebM
	}
	return MimeVideoMP4
}

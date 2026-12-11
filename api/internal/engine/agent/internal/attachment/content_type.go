package attachment

import (
	"bytes"
	"net/http"
	"strings"
)

const (
	imagePrefix = "image/"
	svgContent  = "image/svg+xml"
	svgMarker   = "<svg"
	sniffBytes  = 512
)

func contentType(
	data []byte,
) string {
	detected := http.DetectContentType(data)
	if strings.HasPrefix(detected, imagePrefix) {
		return detected
	}
	head := data[:min(len(data), sniffBytes)]
	if bytes.Contains(head, []byte(svgMarker)) {
		return svgContent
	}
	return detected
}

const (
	syntheticPrefix   = "pasted-image-"
	fallbackExtension = ".bin"
	pngContent        = "image/png"
	jpegContent       = "image/jpeg"
	gifContent        = "image/gif"
	webpContent       = "image/webp"
	pdfContent        = "application/pdf"

	syntheticTimeLayout = "20060102T150405"
)

func SyntheticName(
	contentType string,
	now func() string,
) string {
	return syntheticPrefix + now() + extensionFor(contentType)
}

func extensionFor(
	contentType string,
) string {
	switch contentType {
	case pngContent:
		return ".png"
	case jpegContent:
		return ".jpg"
	case gifContent:
		return ".gif"
	case webpContent:
		return ".webp"
	case pdfContent:
		return ".pdf"
	default:
		return fallbackExtension
	}
}

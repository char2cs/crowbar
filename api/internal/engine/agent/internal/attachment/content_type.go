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

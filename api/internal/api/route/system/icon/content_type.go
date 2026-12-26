package icon

import (
	"net/http"
	"strings"
)

const (
	sniffBytes       = 512
	mediaImagePrefix = "image/"
	mediaSVG         = "image/svg+xml"
	svgMarker        = "<svg"
)

func ContentType(
	data []byte,
) string {
	detected := http.DetectContentType(data)
	if strings.HasPrefix(detected, mediaImagePrefix) {
		return detected
	}
	if containsSVGMarker(data) {
		return mediaSVG
	}
	return detected
}

func containsSVGMarker(
	data []byte,
) bool {
	head := data
	if len(head) > sniffBytes {
		head = head[:sniffBytes]
	}
	return strings.Contains(string(head), svgMarker)
}

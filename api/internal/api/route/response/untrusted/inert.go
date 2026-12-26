package untrusted

import (
	"mime"
	"strings"
)

const (
	svgMediaType = "image/svg+xml"
	pdfMediaType = "application/pdf"
)

func rendersInert(
	contentType string,
) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType == svgMediaType {
		return false
	}
	return mediaType == pdfMediaType || hasInertPrefix(mediaType)
}

func hasInertPrefix(
	mediaType string,
) bool {
	isImage := strings.HasPrefix(mediaType, "image/")
	isAudio := strings.HasPrefix(mediaType, "audio/")
	isVideo := strings.HasPrefix(mediaType, "video/")
	return isImage || isAudio || isVideo
}

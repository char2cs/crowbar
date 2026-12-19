package untrusted

import (
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	sandboxPolicy     = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
	svgMediaType      = "image/svg+xml"
	pdfMediaType      = "application/pdf"
	dispositionInline = "inline"
	dispositionAttach = "attachment"
	headerNoSniff     = "X-Content-Type-Options"
	headerDisposition = "Content-Disposition"
	headerPolicy      = "Content-Security-Policy"
	noSniffValue      = "nosniff"
)

func SetHeaders(
	c *gin.Context,
	contentType string,
) {
	c.Header(headerNoSniff, noSniffValue)
	if rendersInert(contentType) {
		c.Header(headerDisposition, dispositionInline)
		return
	}
	c.Header(headerDisposition, dispositionAttach)
	c.Header(headerPolicy, sandboxPolicy)
}

func Write(
	c *gin.Context,
	contentType string,
	data []byte,
) {
	SetHeaders(c, contentType)
	c.Data(http.StatusOK, contentType, data)
}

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

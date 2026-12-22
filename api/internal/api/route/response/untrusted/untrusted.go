package untrusted

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	sandboxPolicy     = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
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

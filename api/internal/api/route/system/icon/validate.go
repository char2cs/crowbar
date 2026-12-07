package icon

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const msgNotImage = "icon must be an image file"

func Validate(
	c *gin.Context,
	data []byte,
) bool {
	if len(data) > MaxBytes {
		response.WriteErr(c, http.StatusBadRequest, oversizeMessage)
		return false
	}
	if !isImage(data) {
		response.WriteErr(c, http.StatusBadRequest, msgNotImage)
		return false
	}
	return true
}

func isImage(
	data []byte,
) bool {
	return strings.HasPrefix(http.DetectContentType(data), mediaImagePrefix)
}

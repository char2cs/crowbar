package runner

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const tokenRefusedMessage = "invalid runner token"

func fail(
	c *gin.Context,
	err error,
) {
	if c.Request.Context().Err() != nil {
		return
	}
	response.Fail(c, err)
}

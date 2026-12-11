package runner

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const tokenRefusedMessage = "invalid runner token"

func fail(
	c *gin.Context,
	err error,
) {
	if c.Request.Context().Err() != nil {
		return
	}
	if errors.Is(err, agent.ErrUnauthorized) {
		response.WriteErr(c, http.StatusUnauthorized, tokenRefusedMessage)
		return
	}
	response.Fail(c, err)
}

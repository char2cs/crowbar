package request

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const threadParam = "id"

func Bind[Req any](c *gin.Context) (
	req Req,
	ok bool,
) {
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return req, false
	}
	return req, true
}

func ThreadID(c *gin.Context) string {
	return c.Param(threadParam)
}

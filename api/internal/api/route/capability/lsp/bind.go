package lsp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
)

const threadParam = "id"

func bindRequest[Req any](c *gin.Context) (
	req Req,
	ok bool,
) {
	if err := c.ShouldBindJSON(&req); err != nil {
		libs.WriteErr(c, http.StatusBadRequest, err.Error())
		return req, false
	}
	return req, true
}

func threadID(c *gin.Context) string {
	return c.Param(threadParam)
}

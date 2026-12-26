package file

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func createHandler(maker fileaccess.Maker) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := bindBody[createBody](c)
		if !ok {
			return
		}
		if body.Path == "" {
			response.WriteErr(c, http.StatusBadRequest, pathRequiredMsg)
			return
		}
		if err := create(c, maker, body); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusCreated, body.Path)
	}
}

func create(
	c *gin.Context,
	maker fileaccess.Maker,
	body createBody,
) error {
	isDir := body.Type == typeDir || body.Type == typeDirAlt
	if isDir {
		return maker.CreateDir(c.Request.Context(), fileID(c), body.Path)
	}
	return maker.CreateFile(c.Request.Context(), fileID(c), body.Path)
}

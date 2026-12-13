package file

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func deleteHandler(changer fileaccess.Changer) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := deletePath(c)
		if path == "" {
			response.WriteErr(c, http.StatusBadRequest, pathRequiredMsg)
			return
		}
		if err := changer.Delete(c.Request.Context(), fileID(c), path); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, path)
	}
}

func deletePath(c *gin.Context) string {
	var body deleteBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Path == "" {
		return c.Query(pathQuery)
	}
	return body.Path
}

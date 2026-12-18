package change

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func renameHandler(changer fileaccess.Changer) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := bindBody[renameBody](c)
		if !ok {
			return
		}
		if body.Path == "" || body.NewPath == "" {
			response.WriteErr(c, http.StatusBadRequest, renameRequiredMsg)
			return
		}
		if err := changer.Rename(c.Request.Context(), fileID(c), body.Path, body.NewPath); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, body.NewPath)
	}
}

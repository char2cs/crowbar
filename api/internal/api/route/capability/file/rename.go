package file

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func renameHandler(changer fileaccess.Changer) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := bindBody[renameBody](c)
		if !ok {
			return
		}
		if body.Path == "" || body.NewPath == "" {
			libs.WriteErr(c, http.StatusBadRequest, renameRequiredMsg)
			return
		}
		if err := changer.Rename(c.Request.Context(), fileID(c), body.Path, body.NewPath); err != nil {
			libs.Fail(c, err)
			return
		}
		libs.WriteMutationOK(c, http.StatusOK, body.NewPath)
	}
}

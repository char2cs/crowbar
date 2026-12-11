package file

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func copyHandler(changer fileaccess.Changer) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := bindBody[copyBody](c)
		if !ok {
			return
		}
		if body.SourcePath == "" || body.DestPath == "" {
			libs.WriteErr(c, http.StatusBadRequest, copyRequiredMsg)
			return
		}
		if err := changer.Copy(c.Request.Context(), fileID(c), body.SourcePath, body.DestPath); err != nil {
			libs.Fail(c, err)
			return
		}
		libs.WriteMutationOK(c, http.StatusCreated, body.DestPath)
	}
}

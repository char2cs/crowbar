package installation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
)

func uninstall(
	installs extensioninstall.Installs,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(idParam)
		told, err := installs.Uninstall(c.Request.Context(), id)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationNotice(c, http.StatusOK, id, told)
	}
}

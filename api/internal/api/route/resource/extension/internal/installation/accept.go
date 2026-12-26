package installation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
)

func accept(
	installs extensioninstall.Installs,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(idParam)
		if _, err := installs.Accept(c.Request.Context(), id, paired.ClientID(c.Request.Context())); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}

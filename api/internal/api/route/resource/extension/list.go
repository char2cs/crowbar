package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
)

func list(
	installs extensioninstall.Installs,
	reader contribution.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		views, err := installs.List(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, listBody{Extensions: views, SafeMode: reader.SafeMode()})
	}
}

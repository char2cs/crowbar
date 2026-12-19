package level

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	providerselection "github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
)

const pathPermissionLevel = "/providers/permission-level"

func Register(
	guarded *gin.RouterGroup,
	selection providerselection.Selection,
) {
	guarded.GET(pathPermissionLevel, getLevel(selection))
	guarded.PUT(pathPermissionLevel, putLevel(selection))
}

func getLevel(
	selection providerselection.Selection,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		level, err := selection.DefaultPermissionLevel(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, levelBody{Level: level})
	}
}

func putLevel(
	selection providerselection.Selection,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in levelBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := selection.SetDefaultPermissionLevel(c.Request.Context(), in.Level); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, in)
	}
}

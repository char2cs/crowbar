package terminal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

func listProfiles(profiles terminalaccess.Profiles) gin.HandlerFunc {
	return func(c *gin.Context) {
		views, err := profiles.List(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, views)
	}
}

func getProfile(profiles terminalaccess.Profiles) gin.HandlerFunc {
	return func(c *gin.Context) {
		view, err := profiles.Profile(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, view)
	}
}

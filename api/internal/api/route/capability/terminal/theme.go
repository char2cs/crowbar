package terminal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

func getTheme(theme terminalaccess.Theme) gin.HandlerFunc {
	return func(c *gin.Context) {
		view, err := theme.Get(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, view)
	}
}

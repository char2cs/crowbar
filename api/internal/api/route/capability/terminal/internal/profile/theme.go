package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminaltheme "github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

func getTheme(theme terminaltheme.Theme) gin.HandlerFunc {
	return func(c *gin.Context) {
		view, err := theme.Get(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, view)
	}
}

func setTheme(theme terminaltheme.Theme) gin.HandlerFunc {
	return func(c *gin.Context) {
		var view terminalview.ThemeView
		if err := c.ShouldBindJSON(&view); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := theme.Set(c.Request.Context(), view); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

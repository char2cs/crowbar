package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
)

func get(
	reader reading.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		value, err := reader.Get(c.Request.Context(), c.Param(keyParam), c.Query(spaceQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, settingsview.SettingViewOf(value))
	}
}

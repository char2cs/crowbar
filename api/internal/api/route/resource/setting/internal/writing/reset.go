package writing

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
)

func reset(
	reader reading.Reader,
	writer writing.Writer,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		key := c.Param(keyParam)
		space := c.Query(spaceQuery)
		if err := writer.Reset(ctx, key, space); err != nil {
			response.Fail(c, err)
			return
		}
		value, err := reader.Get(ctx, key, space)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, settingsview.SettingViewOf(value))
	}
}

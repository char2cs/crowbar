package writing

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
)

func put(
	reader reading.Reader,
	writer writing.Writer,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		parsed, err := bindBody(c)
		if err != nil {
			response.Fail(c, err)
			return
		}
		ctx := c.Request.Context()
		key := c.Param(keyParam)
		if err := writer.Set(ctx, key, parsed.space, parsed.raw); err != nil {
			response.Fail(c, err)
			return
		}
		value, err := reader.Get(ctx, key, parsed.space)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, settingsview.SettingViewOf(value))
	}
}

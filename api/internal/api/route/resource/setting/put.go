package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
)

func put(
	reader read.Reader,
	writer write.Writer,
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
		response.WriteQueryOK(c, model.SettingViewOf(value))
	}
}

package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
)

func reset(
	reader read.Reader,
	writer write.Writer,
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
		response.WriteQueryOK(c, model.SettingViewOf(value))
	}
}

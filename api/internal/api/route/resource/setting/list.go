package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
)

func list(
	reader usecase.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		values, err := reader.ListCore(c.Request.Context(), c.Query(spaceQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, model.SettingViewsOf(values))
	}
}

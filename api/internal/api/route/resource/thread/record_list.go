package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func list(
	reads read.Read,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		records, err := reads.List(c.Request.Context(), c.Param(scope.SpaceParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		if records == nil {
			records = []model.ThreadView{}
		}
		response.WriteQueryOK(c, records)
	}
}

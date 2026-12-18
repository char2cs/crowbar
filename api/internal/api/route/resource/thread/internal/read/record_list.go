package read

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func list(
	reads usecase.Reads,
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

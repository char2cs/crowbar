package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func list(
	reads usecase.Reads,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		records, err := reads.List(c.Request.Context(), c.Param(spaceParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, viewsOfRecords(records))
	}
}

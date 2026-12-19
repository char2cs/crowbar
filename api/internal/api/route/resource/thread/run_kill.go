package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func kill(
	reads read.Reads,
	halts halt.Halts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		if err := halts.Kill(c.Request.Context(), c.Param(threadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

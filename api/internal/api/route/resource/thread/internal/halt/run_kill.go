package halt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func kill(
	reads usecase.Reads,
	halts usecase.Halts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		if err := halts.Kill(c.Request.Context(), c.Param(scope.ThreadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

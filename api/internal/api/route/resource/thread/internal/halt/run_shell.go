package halt

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func stopShell(
	reads read.Reads,
	halts halt.Halts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		if err := halts.StopShell(c.Request.Context(), c.Param(scope.ThreadParam), c.Param(shellParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusAccepted, c.Param(shellParam))
	}
}

package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
)

func compact(
	reads read.Reads,
	sessions session.Sessions,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		if err := sessions.Compact(c.Request.Context(), c.Param(threadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusAccepted, c.Param(threadParam))
	}
}

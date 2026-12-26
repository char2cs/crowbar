package attribute

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadsurface "github.com/char2cs/crowbar/api/internal/app/usecase/thread/surface"
)

func switchTerminal(
	reads read.Read,
	surface threadsurface.Surface,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		sessionID, err := surface.SwitchToTerminal(c.Request.Context(), c.Param(scope.ThreadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, sessionID)
	}
}

func switchNative(
	reads read.Read,
	surface threadsurface.Surface,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		if err := surface.SwitchToNative(c.Request.Context(), c.Param(scope.ThreadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

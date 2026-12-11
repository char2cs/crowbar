package thread

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func switchTerminal(
	reads usecase.Reads,
	surface usecase.Surface,
) gin.HandlerFunc {
	return switchSurface(reads, surface.SwitchToTerminal)
}

func switchNative(
	reads usecase.Reads,
	surface usecase.Surface,
) gin.HandlerFunc {
	return switchSurface(reads, surface.SwitchToNative)
}

func switchSurface(
	reads usecase.Reads,
	apply func(context.Context, string) error,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		id := c.Param(threadParam)
		if err := apply(c.Request.Context(), id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}

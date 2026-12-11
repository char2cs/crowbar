package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func telemetry(
	reads usecase.Reads,
	artifacts usecase.Artifacts,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		report, found := artifacts.Telemetry(c.Request.Context(), c.Param(threadParam))
		if !found {
			response.WriteNoContent(c)
			return
		}
		response.WriteQueryOK(c, report)
	}
}

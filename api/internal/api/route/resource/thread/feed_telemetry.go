package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func telemetry(
	reads read.Reads,
	artifacts artifact.Artifacts,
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

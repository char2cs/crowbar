package signal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func handoff(
	reads read.Read,
	artifacts artifact.Artifact,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		assembled, err := artifacts.Handoff(c.Request.Context(), c.Param(scope.ThreadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, promptview.HandoffView{Handoff: assembled})
	}
}

package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func handoff(
	reads usecase.Reads,
	artifacts usecase.Artifacts,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		assembled, err := artifacts.Handoff(c.Request.Context(), c.Param(threadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, model.ThreadHandoffView{Handoff: assembled})
	}
}

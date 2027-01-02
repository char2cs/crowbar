package prompt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const (
	onlyParam  = "only"
	onlyQueued = "queued"
)

func retract(
	reads read.Read,
	prompts threadprompt.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		takeBack := prompts.Retract
		if c.Query(onlyParam) == onlyQueued {
			takeBack = prompts.Unqueue
		}
		result, err := takeBack(c.Request.Context(), c.Param(scope.ThreadParam), c.Param(requestParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, result)
	}
}

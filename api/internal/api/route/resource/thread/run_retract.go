package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/prompt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func retract(
	reads read.Reads,
	prompts threadprompt.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		result, err := prompts.Retract(c.Request.Context(), c.Param(threadParam), c.Param(requestParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, result)
	}
}

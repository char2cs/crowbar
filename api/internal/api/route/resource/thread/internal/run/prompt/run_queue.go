package prompt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func sendQueued(
	reads read.Read,
	prompts threadprompt.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		if err := prompts.SendQueued(c.Request.Context(), c.Param(scope.ThreadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

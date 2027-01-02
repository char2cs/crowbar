package run

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const requestIDQuery = "requestId"

func outcomes(
	reads read.Read,
	prompts threadprompt.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		found, err := prompts.Outcomes(c.Request.Context(), c.Param(scope.ThreadParam), c.QueryArray(requestIDQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, found)
	}
}

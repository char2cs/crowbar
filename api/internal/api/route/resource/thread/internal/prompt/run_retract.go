package prompt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func retract(
	reads usecase.Reads,
	prompts usecase.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		result, err := prompts.Retract(c.Request.Context(), c.Param(scope.ThreadParam), c.Param(requestParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, result)
	}
}

package prompt

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const takeBackParam = "takeBack"

type takeBack = func(
	prompts threadprompt.Prompts,
	ctx context.Context,
	thread, request, takeBack string,
) (
	promptview.RetractView,
	error,
)

func retract(
	reads read.Read,
	prompts threadprompt.Prompts,
	take takeBack,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		result, err := take(prompts, c.Request.Context(), c.Param(scope.ThreadParam), c.Param(requestParam), c.Query(takeBackParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, result)
	}
}

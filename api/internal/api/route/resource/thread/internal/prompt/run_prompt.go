package prompt

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func prompt(
	reads usecase.Reads,
	prompts usecase.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var in runPromptBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		submission, err := prompts.Send(c.Request.Context(), usecase.SendRequest{
			Thread:    c.Param(scope.ThreadParam),
			Text:      in.Text,
			RequestID: in.ClientRequestID,
			RetryOf:   in.RetryOf,
			Provider:  in.Provider,
			Selection: in.selection(),
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, submission)
	}
}

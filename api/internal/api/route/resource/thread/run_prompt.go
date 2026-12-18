package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/prompt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func prompt(
	reads read.Reads,
	prompts threadprompt.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		var in runPromptBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		submission, err := prompts.Send(c.Request.Context(), threadprompt.SendRequest{
			Thread:    c.Param(threadParam),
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

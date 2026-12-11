package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type promptBody struct {
	Text            string  `json:"text"`
	ClientRequestID string  `json:"clientRequestId"`
	RetryOf         string  `json:"retryOf"`
	Provider        string  `json:"provider"`
	Model           *string `json:"model"`
	Effort          *string `json:"effort"`
}

func (b promptBody) selection() (
	selection *usecase.SendSelection,
) {
	if b.Model == nil && b.Effort == nil {
		return nil
	}
	return &usecase.SendSelection{Model: valueOf(b.Model), Effort: valueOf(b.Effort)}
}

func valueOf(
	text *string,
) string {
	if text == nil {
		return ""
	}
	return *text
}

func prompt(
	reads usecase.Reads,
	prompts usecase.Prompts,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		var in promptBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		submission, err := prompts.Send(c.Request.Context(), usecase.SendRequest{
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

package prompt

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/answer"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const messageAnswerRequired = "answerId is required"

func answerTerminalWait(
	reads read.Reads,
	answers answer.Answers,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var in struct {
			AnswerID string `json:"answerId"`
		}
		if err := c.ShouldBindJSON(&in); err != nil || in.AnswerID == "" {
			response.WriteErr(c, http.StatusBadRequest, messageAnswerRequired)
			return
		}
		if err := answers.AnswerTerminalWait(c.Request.Context(), c.Param(scope.ThreadParam), in.AnswerID); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, c.Param(scope.ThreadParam))
	}
}

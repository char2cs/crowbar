package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const messageAnswerRequired = "answerId is required"

func answerTerminalWait(
	reads usecase.Reads,
	answers usecase.Answers,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		var in struct {
			AnswerID string `json:"answerId"`
		}
		if err := c.ShouldBindJSON(&in); err != nil || in.AnswerID == "" {
			response.WriteErr(c, http.StatusBadRequest, messageAnswerRequired)
			return
		}
		if err := answers.AnswerTerminalWait(c.Request.Context(), c.Param(threadParam), in.AnswerID); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, c.Param(threadParam))
	}
}

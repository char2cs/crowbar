package prompt

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/answer"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func answerChoice(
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
			OptionIDs []string        `json:"optionIds"`
			Reason    string          `json:"reason"`
			Content   json.RawMessage `json:"content"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		err := answers.Answer(c.Request.Context(), answer.AnswerRequest{
			Thread:  c.Param(scope.ThreadParam),
			Choice:  c.Param(choiceParam),
			Options: in.OptionIDs,
			Reason:  in.Reason,
			Content: in.Content,
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, c.Param(choiceParam))
	}
}

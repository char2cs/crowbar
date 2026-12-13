package ext

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func action(
	actions Actions,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id, err := domain.NewExtensionID(c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		var body actionBody
		if err = c.ShouldBindJSON(&body); err != nil {
			response.Fail(c, problem.New(problem.InvalidArgument, badBody))
			return
		}
		req, err := body.request(id)
		if err != nil {
			response.Fail(c, err)
			return
		}
		req.OperationID = libs.IdempotencyKey(c)
		result, err := actions.Action(c.Request.Context(), req)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, actionView{Value: result.Value})
	}
}

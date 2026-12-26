package action

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	pathAction = "/ext/:id/action"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	actions Performer,
) {
	guarded.POST(pathAction, handler(actions))
}

func handler(
	actions Performer,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id, err := extension.NewID(c.Param(idParam))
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
		req.OperationID = operationID(c)
		result, err := actions.Action(c.Request.Context(), req)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, body.view(result))
	}
}

func operationID(
	c *gin.Context,
) string {
	if key := c.GetHeader(idempotency.Header); key != "" {
		return key
	}
	return uuid.NewString()
}

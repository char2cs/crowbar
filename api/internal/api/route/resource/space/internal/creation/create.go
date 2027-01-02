package creation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	spacecreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const idempotencyHeader = "Idempotency-Key"

func create(
	creator spacecreate.Creator,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in createBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, problem.New(problem.InvalidArgument, err.Error()))
			return
		}
		created, err := creator.Create(c.Request.Context(), newID(c), in.Name, in.Path, in.Theme)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, spaceview.ViewOf(created))
	}
}

func newID(
	c *gin.Context,
) string {
	if key := c.GetHeader(idempotencyHeader); key != "" {
		return key
	}
	return uuid.NewString()
}

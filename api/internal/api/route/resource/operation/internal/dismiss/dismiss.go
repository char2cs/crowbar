package dismiss

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

const (
	path    = "/operations/:id"
	idParam = "id"
)

func Register(
	guarded *gin.RouterGroup,
	dismisser Dismisser,
) {
	guarded.DELETE(path, handler(dismisser))
}

func handler(
	dismisser Dismisser,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		op, err := dismisser.Dismiss(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, model.OperationViewOf(op))
	}
}

package dismissal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
)

const (
	path    = "/operations/:id"
	idParam = "id"
)

func Register(
	guarded *gin.RouterGroup,
	dismisser Operations,
) {
	guarded.DELETE(path, handler(dismisser))
}

func handler(
	dismisser Operations,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		op, err := dismisser.Dismiss(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, operationview.ViewOf(op))
	}
}

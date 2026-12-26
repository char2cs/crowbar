package cancellation

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
)

const (
	path    = "/operations/:id/cancel"
	idParam = "id"
)

func Register(
	guarded *gin.RouterGroup,
	canceller Operations,
) {
	guarded.POST(path, handler(canceller))
}

func handler(
	canceller Operations,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		op, err := canceller.Cancel(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, operationview.ViewOf(op))
	}
}

package operation

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
)

func list(
	reader Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ops, err := reader.List(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, operationview.ViewsOf(ops))
	}
}

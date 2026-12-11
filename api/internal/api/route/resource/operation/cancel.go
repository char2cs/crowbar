package operation

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

func cancel(
	controller Controller,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		op, err := controller.Cancel(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, model.OperationViewOf(op))
	}
}

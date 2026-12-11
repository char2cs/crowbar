package operation

import (
	"github.com/gin-gonic/gin"
)

const (
	pathOperations = "/operations"
	pathOperation  = "/operations/:id"
	pathCancel     = "/operations/:id/cancel"
	pathRetry      = "/operations/:id/retry"
	idParam        = "id"
)

func Register(
	guarded *gin.RouterGroup,
	reader Reader,
	controller Controller,
	dismisser Dismisser,
) {
	guarded.GET(pathOperations, list(reader))
	guarded.POST(pathCancel, cancel(controller))
	guarded.POST(pathRetry, retry(reader, controller))
	guarded.DELETE(pathOperation, dismiss(dismisser))
}

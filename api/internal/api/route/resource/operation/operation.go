package operation

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/cancel"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/dismiss"
)

const (
	pathOperations = "/operations"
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
	cancel.Register(guarded, controller)
	guarded.POST(pathRetry, retry(reader, controller))
	dismiss.Register(guarded, dismisser)
}

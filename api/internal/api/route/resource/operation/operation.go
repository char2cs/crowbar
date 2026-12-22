package operation

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/cancellation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/dismissal"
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
	cancellation.Register(guarded, controller)
	guarded.POST(pathRetry, retry(reader, controller))
	dismissal.Register(guarded, dismisser)
}

package placement

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	pathPlacement  = scope.Thread + "/placement"
	pathCancelMove = scope.Thread + "/move/cancel"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.PATCH(pathPlacement, place(threads.Reads, threads.Structure))
	guarded.POST(pathCancelMove, cancelMove(threads.Reads, threads.Structure))
}

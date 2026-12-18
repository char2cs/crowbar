package halt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	shellParam = "shellId"

	pathStopShell = scope.Thread + "/shells/:shellId/stop"
	pathStop      = scope.Thread + "/stop"
	pathKill      = scope.Thread + "/kill"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathStopShell, stopShell(threads.Reads, threads.Halts))
	guarded.POST(pathStop, stop(threads.Reads, threads.Halts))
	guarded.POST(pathKill, kill(threads.Reads, threads.Halts))
}

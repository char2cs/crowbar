package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func registerReads(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.GET(scope.Threads, list(threads.Reads))
	guarded.GET(scope.Thread, get(threads.Reads))
}

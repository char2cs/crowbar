package record

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/record/attribute"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/record/placement"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const pathRetry = scope.Thread + "/retry"

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(scope.Threads, create(threads.Creation))
	guarded.DELETE(scope.Thread, remove(threads.Reads, threads.Structure))
	guarded.POST(pathRetry, retry(threads.Reads, threads.Retries))
	attribute.Register(guarded, threads)
	placement.Register(guarded, threads)
}

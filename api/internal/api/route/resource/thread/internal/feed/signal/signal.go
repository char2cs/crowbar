package signal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	domainslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	pathTelemetry = scope.Thread + "/telemetry"
	pathHandoff   = scope.Thread + "/handoff"
	pathSlash     = scope.Thread + "/slash-catalog"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash domainslash.Slash,
) {
	guarded.GET(pathTelemetry, telemetry(threads.Reads, threads.Artifacts))
	guarded.GET(pathHandoff, handoff(threads.Reads, threads.Artifacts))
	guarded.GET(pathSlash, slashCatalog(threads.Reads, slash))
}

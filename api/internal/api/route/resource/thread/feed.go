package thread

import (
	"github.com/gin-gonic/gin"

	providerslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	seqParam = "seq"
	refParam = "ref"

	pathRows      = pathThread + "/rows"
	pathRow       = pathRows + "/:seq"
	pathBlob      = pathThread + "/blobs/:ref"
	pathTelemetry = pathThread + "/telemetry"
	pathHandoff   = pathThread + "/handoff"
	pathSlash     = pathThread + "/slash-catalog"
)

func registerFeed(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash providerslash.Slash,
) {
	guarded.GET(pathRows, rows(threads.Reads, threads.Feeds))
	guarded.GET(pathRow, row(threads.Reads, threads.Feeds))
	guarded.GET(pathBlob, blob(threads.Reads, threads.Artifacts))
	guarded.GET(pathTelemetry, telemetry(threads.Reads, threads.Artifacts))
	guarded.GET(pathHandoff, handoff(threads.Reads, threads.Artifacts))
	guarded.GET(pathSlash, slashCatalog(threads.Reads, slash))
}

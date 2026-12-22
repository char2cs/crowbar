package feed

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/feed/signal"
	domainslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	seqParam = "seq"
	refParam = "ref"

	pathRows = scope.Thread + "/rows"
	pathRow  = pathRows + "/:seq"
	pathBlob = scope.Thread + "/blobs/:ref"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash domainslash.Slash,
) {
	guarded.GET(pathRows, rows(threads.Reads, threads.Feeds))
	guarded.GET(pathRow, row(threads.Reads, threads.Feeds))
	guarded.GET(pathBlob, blob(threads.Reads, threads.Artifacts))
	signal.Register(guarded, threads, slash)
}

package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/feed"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/record"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run"
	domainslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash domainslash.Slash,
) {
	attachment.Register(guarded, threads)
	feed.Register(guarded, threads, slash)
	record.Register(guarded, threads)
	registerReads(guarded, threads)
	run.Register(guarded, threads)
}

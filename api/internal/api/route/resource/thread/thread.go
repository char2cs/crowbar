package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/chunk"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/edit"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/feed"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/halt"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/placement"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/signal"
	domainslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash domainslash.Slash,
) {
	attachment.Register(guarded, threads)
	chunk.Register(guarded, threads)
	feed.Register(guarded, threads)
	signal.Register(guarded, threads, slash)
	lifecycle.Register(guarded, threads)
	read.Register(guarded, threads)
	edit.Register(guarded, threads)
	placement.Register(guarded, threads)
	prompt.Register(guarded, threads)
	halt.Register(guarded, threads)
	run.Register(guarded, threads)
}

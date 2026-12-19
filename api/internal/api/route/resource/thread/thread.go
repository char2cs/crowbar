package thread

import (
	"github.com/gin-gonic/gin"

	providerslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	spaceParam  = "id"
	threadParam = "threadId"

	pathThreads        = "/spaces/:id/threads"
	pathThread         = pathThreads + "/:threadId"
	pathRetry          = pathThread + "/retry"
	pathRename         = pathThread + "/rename"
	pathSelection      = pathThread + "/selection"
	pathPermission     = pathThread + "/permission-level"
	pathPlacement      = pathThread + "/placement"
	pathCancelMove     = pathThread + "/move/cancel"
	pathSwitchTerminal = pathThread + "/switch-to-terminal"
	pathSwitchNative   = pathThread + "/switch-to-native"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
	slash providerslash.Slash,
) {
	registerAttachments(guarded, threads)
	registerFeed(guarded, threads, slash)
	guarded.POST(pathThreads, create(threads.Creation))
	guarded.GET(pathThreads, list(threads.Reads))
	guarded.GET(pathThread, get(threads.Reads))
	guarded.DELETE(pathThread, remove(threads.Reads, threads.Structure))
	guarded.POST(pathRetry, retry(threads.Reads, threads.Retries))
	guarded.POST(pathRename, rename(threads.Reads, threads.Edits))
	guarded.PATCH(pathSelection, selection(threads.Reads, threads.Edits))
	guarded.PUT(pathPermission, permission(threads.Reads, threads.Edits))
	guarded.PATCH(pathPlacement, place(threads.Reads, threads.Structure))
	guarded.POST(pathCancelMove, cancelMove(threads.Reads, threads.Structure))
	guarded.POST(pathSwitchTerminal, switchTerminal(threads.Reads, threads.Surface))
	guarded.POST(pathSwitchNative, switchNative(threads.Reads, threads.Surface))
	registerRuns(guarded, threads)
}

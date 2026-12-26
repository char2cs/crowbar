package attribute

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	pathRename         = scope.Thread + "/rename"
	pathSelection      = scope.Thread + "/selection"
	pathPermission     = scope.Thread + "/permission-level"
	pathSwitchTerminal = scope.Thread + "/switch-to-terminal"
	pathSwitchNative   = scope.Thread + "/switch-to-native"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathRename, rename(threads.Reads, threads.Edits))
	guarded.PATCH(pathSelection, selection(threads.Reads, threads.Edits))
	guarded.PUT(pathPermission, permission(threads.Reads, threads.Edits))
	guarded.POST(pathSwitchTerminal, switchTerminal(threads.Reads, threads.Surface))
	guarded.POST(pathSwitchNative, switchNative(threads.Reads, threads.Surface))
}

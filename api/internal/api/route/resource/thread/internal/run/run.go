package run

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run/halt"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run/prompt"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	pathSwitch   = scope.Thread + "/switch"
	pathResume   = scope.Thread + "/resume"
	pathCompact  = scope.Thread + "/compact"
	pathOutcomes = scope.Thread + "/prompt-outcomes"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathSwitch, switchProvider(threads.Reads, threads.Sessions))
	guarded.POST(pathResume, resume(threads.Reads, threads.Sessions))
	guarded.POST(pathCompact, compact(threads.Reads, threads.Sessions))
	guarded.GET(pathOutcomes, outcomes(threads.Reads, threads.Prompts))
	prompt.Register(guarded, threads)
	halt.Register(guarded, threads)
}

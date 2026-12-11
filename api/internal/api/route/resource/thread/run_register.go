package thread

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	choiceParam  = "choiceId"
	shellParam   = "shellId"
	requestParam = "requestId"

	pathPrompts      = pathThread + "/prompts"
	pathRetract      = pathPrompts + "/:requestId/retract"
	pathChoiceAnswer = pathThread + "/choices/:choiceId/answer"
	pathTerminalWait = pathThread + "/terminal-wait/answer"
	pathSwitch       = pathThread + "/switch"
	pathResume       = pathThread + "/resume"
	pathCompact      = pathThread + "/compact"
	pathStopShell    = pathThread + "/shells/:shellId/stop"
	pathStop         = pathThread + "/stop"
	pathKill         = pathThread + "/kill"
)

func registerRuns(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathPrompts, prompt(threads.Reads, threads.Prompts))
	guarded.POST(pathRetract, retract(threads.Reads, threads.Prompts))
	guarded.POST(pathChoiceAnswer, answerChoice(threads.Reads, threads.Answers))
	guarded.POST(pathTerminalWait, answerTerminalWait(threads.Reads, threads.Answers))
	guarded.POST(pathSwitch, switchProvider(threads.Reads, threads.Sessions))
	guarded.POST(pathResume, resume(threads.Reads, threads.Sessions))
	guarded.POST(pathCompact, compact(threads.Reads, threads.Sessions))
	guarded.POST(pathStopShell, stopShell(threads.Reads, threads.Halts))
	guarded.POST(pathStop, stop(threads.Reads, threads.Halts))
	guarded.POST(pathKill, kill(threads.Reads, threads.Halts))
}

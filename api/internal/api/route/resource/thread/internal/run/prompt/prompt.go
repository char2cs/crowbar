package prompt

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
)

const (
	choiceParam  = "choiceId"
	requestParam = "requestId"

	pathPrompts      = scope.Thread + "/prompts"
	pathRetract      = pathPrompts + "/:requestId/retract"
	pathUnqueue      = pathPrompts + "/:requestId/unqueue"
	pathQueueSend    = scope.Thread + "/queue/send"
	pathChoiceAnswer = scope.Thread + "/choices/:choiceId/answer"
	pathTerminalWait = scope.Thread + "/terminal-wait/answer"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathPrompts, prompt(threads.Reads, threads.Prompts))
	guarded.POST(pathRetract, retract(threads.Reads, threads.Prompts, threadprompt.Prompts.Retract))
	guarded.POST(pathUnqueue, retract(threads.Reads, threads.Prompts, threadprompt.Prompts.Unqueue))
	guarded.POST(pathQueueSend, sendQueued(threads.Reads, threads.Prompts))
	guarded.POST(pathChoiceAnswer, answerChoice(threads.Reads, threads.Answers))
	guarded.POST(pathTerminalWait, answerTerminalWait(threads.Reads, threads.Answers))
}

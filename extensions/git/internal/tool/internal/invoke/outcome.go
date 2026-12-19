package invoke

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

func Done(text string) answer.ToolOutcome {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: text}}
}

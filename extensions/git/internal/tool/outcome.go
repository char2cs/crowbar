package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

func done(text string) answer.ToolOutcome {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: text}}
}

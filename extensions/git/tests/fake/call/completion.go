package call

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

type Completion struct {
	WaitID   string
	Result   turn.ToolResult
	Failure  string
	TimedOut bool
}

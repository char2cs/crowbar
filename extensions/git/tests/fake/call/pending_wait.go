package call

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

type pendingWait struct {
	topic     string
	deadline  time.Time
	onTimeout turn.ToolResult
}

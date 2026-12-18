package call

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"time"
)

type pendingWait struct {
	topic     string
	deadline  time.Time
	onTimeout turn.ToolResult
}

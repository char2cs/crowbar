package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Change struct {
	ThreadID string
	Wait     terminal.Wait
}

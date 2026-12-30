package quiet

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
)

type Verdict struct {
	State    background.State
	End      background.End
	Reason   string
	Asks     string
	ResetsAt time.Time
}

func (v Verdict) Working() bool { return v.State == background.StateWorking }

package background

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ChatStatus struct {
	Thread      thread.ID
	Title       string
	State       State
	End         End
	Reason      string
	Asks        string
	Text        string
	Level       string
	Cwd         string
	ResetsAt    time.Time
	PersonWrote bool
}

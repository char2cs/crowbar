package blocker

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Facts struct {
	Work      porcelain.Work
	Threads   []discussion.Thread
	Changed   bool
	Committed bool
}

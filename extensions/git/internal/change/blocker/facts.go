package blocker

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Facts struct {
	Snap      porcelain.Snapshot
	Summaries []summary.Summary
	Threads   []discussion.Thread
	Clashes   bool
}

package blocker

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type Facts struct {
	Snap      status.Snapshot
	Summaries []summary.Summary
	Threads   []review.Thread
}

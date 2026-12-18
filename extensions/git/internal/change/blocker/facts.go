package blocker

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type Facts struct {
	Snap      status.Snapshot
	Summaries []diff.Summary
	Threads   []review.Thread
}

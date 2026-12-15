package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type facts struct {
	snap      status.Snapshot
	summaries []diff.Summary
	threads   []review.Thread
}

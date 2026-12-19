package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
)

const RetryKind = lifecycle.RetryKind

type (
	Deps            = lifecycle.Deps
	MergeRequest    = combine.MergeRequest
	ReparentRequest = reparent.Request
	MergeResult     = combine.MergeResult
	ReparentResult  = reparent.Result
	BusyError       = refuse.BusyError
	LockedError     = refuse.LockedError
	RefusedError    = refuse.RefusedError
)

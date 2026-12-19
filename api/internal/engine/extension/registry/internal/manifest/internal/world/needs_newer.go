package world

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const NeedsNewerReason = "needs a newer Crowbar"

var ErrNeedsNewer = problem.New(problem.Unprocessable, NeedsNewerReason)

type NeedsNewer struct {
	Key    string
	Reason string
}

func (e NeedsNewer) Error() string {
	return ErrNeedsNewer.Error() + ": " + e.Key + ": " + e.Reason
}

func (e NeedsNewer) Unwrap() error { return ErrNeedsNewer }

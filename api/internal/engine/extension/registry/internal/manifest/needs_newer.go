package manifest

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNeedsNewer = problem.New(problem.Unprocessable, "needs a newer Crowbar")

type NeedsNewer struct {
	Key    string
	Reason string
}

func (e NeedsNewer) Error() string {
	return ErrNeedsNewer.Error() + ": " + e.Key + ": " + e.Reason
}

func (e NeedsNewer) Unwrap() error { return ErrNeedsNewer }

package record

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	ExitNeedsNewer   = 13
	needsNewerReason = "needs a newer Crowbar"
)

var ErrNeedsNewer = problem.New(problem.Unprocessable, needsNewerReason)

type NeedsNewer struct {
	ID domain.ExtensionID
}

func (e NeedsNewer) Error() string { return ErrNeedsNewer.Error() + ": " + e.ID.String() }

func (e NeedsNewer) Unwrap() error { return ErrNeedsNewer }

func (e NeedsNewer) Exit() int { return ExitNeedsNewer }

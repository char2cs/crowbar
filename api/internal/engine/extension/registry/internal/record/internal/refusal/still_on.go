package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const ExitStillOn = 15

var ErrStillOn = problem.New(problem.Conflict, "Turn it off in Crowbar first")

type StillOn struct {
	ID domain.ExtensionID
}

func (e StillOn) Error() string { return ErrStillOn.Error() + ": " + e.ID.String() }

func (e StillOn) Unwrap() error { return ErrStillOn }

func (e StillOn) Exit() int { return ExitStillOn }

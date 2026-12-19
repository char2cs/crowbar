package continuation

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOff = problem.New(problem.Unavailable, "extension is off")

type Off struct {
	Extension string
}

func (e Off) Error() string { return e.Extension + " is off" }

func (e Off) Unwrap() error { return ErrOff }

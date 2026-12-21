package verdict

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRefused = problem.New(problem.Forbidden, "refused")

type refused struct {
	reason string
}

func Refuse(
	reason string,
) Denial {
	return refused{reason: reason}
}

func (e refused) Error() string { return ErrRefused.Error() + ": " + e.reason }

func (e refused) Unwrap() error { return ErrRefused }

func (e refused) Detail() string { return e.reason }

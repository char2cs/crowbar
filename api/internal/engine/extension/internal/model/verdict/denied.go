package verdict

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrDenied = problem.New(problem.Forbidden, "denied")

type Denied struct {
	Denial Denial
}

func (e Denied) Error() string { return e.Denial.Error() }

func (e Denied) Unwrap() []error { return []error{ErrDenied, e.Denial} }

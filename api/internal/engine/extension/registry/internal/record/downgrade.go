package record

import "github.com/char2cs/crowbar/api/internal/domain/problem"

const ExitDowngrade = 12

var ErrDowngrade = problem.New(problem.Conflict, "downgrade refused")

type Downgrade struct {
	Installed Version
	Offered   Version
}

func (e Downgrade) Error() string {
	return ErrDowngrade.Error() + ": " + e.Offered.String() + " is below installed " + e.Installed.String()
}

func (e Downgrade) Unwrap() error { return ErrDowngrade }

func (e Downgrade) Exit() int { return ExitDowngrade }

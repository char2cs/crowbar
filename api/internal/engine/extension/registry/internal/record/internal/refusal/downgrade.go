package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/release"
)

const ExitDowngrade = 12

var ErrDowngrade = problem.New(problem.Conflict, "downgrade refused")

type Downgrade struct {
	Installed release.Version
	Offered   release.Version
}

func (e Downgrade) Error() string {
	return ErrDowngrade.Error() + ": " + e.Offered.String() + " is below installed " + e.Installed.String()
}

func (e Downgrade) Unwrap() error { return ErrDowngrade }

func (e Downgrade) Exit() int { return ExitDowngrade }

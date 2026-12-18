package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const ExitBundled = 16

var ErrBundled = problem.New(problem.Forbidden, "bundled extensions can be turned off, not uninstalled")

type Bundled struct {
	ID domain.ExtensionID
}

func (e Bundled) Error() string { return ErrBundled.Error() + ": " + e.ID.String() }

func (e Bundled) Unwrap() error { return ErrBundled }

func (e Bundled) Exit() int { return ExitBundled }

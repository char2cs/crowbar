package probe

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnsupported             = errors.New("agents: provider declares no model discovery")
	ErrInvalidWorkdir          = errors.New("agents: model discovery worktree is invalid")
	ErrMalformedOutput         = errors.New("agents: model discovery output is malformed")
	ErrCatalogInvalidWorkdir   = problem.New(problem.Conflict, "agents: catalog worktree is invalid")
	ErrCatalogUnsupported      = errors.New("agents: provider declares no slash catalog")
	ErrCatalogMalformedOutput  = errors.New("agents: provider catalogue output is malformed")
	ErrProbeTimeout            = errors.New("agents: catalog probe timed out")
	ErrProbeOutputLimit        = errors.New("agents: provider command exceeded its output limit")
	ErrProbeCommandUnavailable = errors.New("agents: provider command is unavailable")
)

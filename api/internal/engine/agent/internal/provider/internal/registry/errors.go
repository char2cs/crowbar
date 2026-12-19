package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrDisabled = problem.New(problem.InvalidArgument, "agent: provider disabled")
	ErrBlocked  = problem.New(problem.Unprocessable, "agent: descriptor has errors")
	ErrExists   = problem.New(problem.InvalidArgument, "agent: provider already exists")
)

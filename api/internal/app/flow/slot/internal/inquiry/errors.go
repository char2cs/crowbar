package inquiry

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnknownMode   = problem.New(problem.InvalidArgument, "slot: mode must be new or import")
	ErrUnknownFolder = problem.New(problem.NotFound, "slot: folder not found")
)

package problem

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrNotFound         = problem.ErrNotFound
	ErrConflict         = problem.ErrConflict
	ErrInvalidArgument  = problem.ErrInvalidArgument
	ErrUnprocessable    = problem.ErrUnprocessable
	ErrBadGateway       = problem.ErrBadGateway
	ErrUnavailable      = problem.ErrUnavailable
	ErrTimeout          = problem.ErrTimeout
	ErrFailedDependency = problem.ErrFailedDependency
)

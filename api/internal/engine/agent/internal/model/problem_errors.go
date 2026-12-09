package model

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrProblemNotFound        = problem.ErrNotFound
	ErrProblemConflict        = problem.ErrConflict
	ErrProblemInvalidArgument = problem.ErrInvalidArgument
	ErrProblemUnprocessable   = problem.ErrUnprocessable
)

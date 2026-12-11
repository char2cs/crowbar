package domain

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrTerminalCommandNotFound = problem.New(problem.FailedDependency, "terminal: command not found")
	ErrTerminalSessionNotFound = problem.New(problem.NotFound, "terminal: session not found")
)

package terminal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrCommandNotFound = problem.New(problem.FailedDependency, "terminal: command not found")
	ErrSessionNotFound = problem.New(problem.NotFound, "terminal: session not found")
)

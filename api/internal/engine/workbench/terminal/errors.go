package terminal

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrSessionNotFound = problem.New(problem.NotFound, "terminal: session not found")

var ErrShuttingDown = errors.New("terminal: engine is shutting down")

var ErrCommandNotFound = problem.New(problem.FailedDependency, "terminal: command not found")

var ErrScreenStateUnavailable = errors.New("terminal: screen state unavailable")

var ErrProfileNotFound = problem.New(problem.NotFound, "terminal: profile not found")

var ErrThemeUnparseable = problem.New(
	problem.InvalidArgument,
	`terminal: theme requires at least one parseable colour ("#rgb", "#rrggbb" or "#rrggbbaa")`,
)

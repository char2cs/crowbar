package terminal

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

var ErrSessionNotFound = terminal.ErrSessionNotFound

var ErrShuttingDown = errors.New("terminal: engine is shutting down")

var ErrCommandNotFound = terminal.ErrCommandNotFound

var ErrScreenStateUnavailable = errors.New("terminal: screen state unavailable")

var ErrProfileNotFound = problem.New(problem.NotFound, "profile not found")

var ErrThemeUnparseable = problem.New(
	problem.InvalidArgument,
	`theme requires at least one parseable colour ("#rgb", "#rrggbb" or "#rrggbbaa")`,
)

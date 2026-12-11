package terminal

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrSessionNotFound = domain.ErrTerminalSessionNotFound

var ErrShuttingDown = errors.New("terminal: engine is shutting down")

var ErrCommandNotFound = domain.ErrTerminalCommandNotFound

var ErrScreenStateUnavailable = errors.New("terminal: screen state unavailable")

var ErrProfileNotFound = problem.New(problem.NotFound, "profile not found")

var ErrThemeUnparseable = problem.New(
	problem.InvalidArgument,
	`theme requires at least one parseable colour ("#rgb", "#rrggbb" or "#rrggbbaa")`,
)

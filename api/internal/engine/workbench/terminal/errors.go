package terminal

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
)

var ErrSessionNotFound = domain.ErrTerminalSessionNotFound

var ErrShuttingDown = reap.ErrShuttingDown

var ErrCommandNotFound = domain.ErrTerminalCommandNotFound

var ErrScreenStateUnavailable = errors.New("terminal: screen state unavailable")

var ErrProfileNotFound = catalog.ErrNotFound

var ErrThemeUnparseable = palette.ErrUnparseable

var ErrProfileIDMissing = profilerow.ErrIDMissing

package step

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/history"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Env struct {
	Home    home.Home
	Log     *slog.Logger
	Earlier tally.Marks
	Notes   map[string]tally.Note
	History history.History
}

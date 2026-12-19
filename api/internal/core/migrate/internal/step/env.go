package step

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/history"
)

type Env struct {
	Home    home.Home
	Log     *slog.Logger
	Earlier count.Marks
	Notes   map[string]count.Note
	History history.History
}

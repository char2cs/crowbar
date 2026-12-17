package migrate

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Env struct {
	Home    home.Home
	Log     *slog.Logger
	Earlier Marks
	Notes   map[string]Note
	History History
}

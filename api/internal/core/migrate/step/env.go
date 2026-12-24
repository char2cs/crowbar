package step

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Env struct {
	Home    home.Home
	Log     *slog.Logger
	Earlier tally.Marks
	Notes   map[string]tally.Note
	History History
	Told    func(detail string)
}

func (e Env) Report(
	detail string,
) {
	if e.Told != nil {
		e.Told(detail)
	}
}

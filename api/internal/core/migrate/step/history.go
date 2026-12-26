package step

import (
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type History struct {
	home home.Home
	view outcome.View
}

func NewHistory(
	h home.Home,
	v outcome.View,
) History {
	return History{home: h, view: v}
}

func (h History) CompletedAt(
	layout int,
) bool {
	return h.view.CompletedAt(layout)
}

func (h History) Notes(
	id ID,
) map[string]tally.Note {
	return h.view.Notes(id.Number, id.Name)
}

func (h History) Marks(
	id ID,
) tally.Marks {
	return h.view.Checkpoints(id.Number, id.Name)
}

func (h History) Backup() (
	string,
	error,
) {
	backups, err := backup.List(h.home)
	if err != nil || len(backups) == 0 {
		return "", err
	}
	return backups[len(backups)-1], nil
}

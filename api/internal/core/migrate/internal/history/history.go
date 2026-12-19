package history

import (
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

type History struct {
	home home.Home
	view view.View
}

func New(
	h home.Home,
	v view.View,
) History {
	return History{home: h, view: v}
}

func (h History) CompletedAt(
	layout int,
) bool {
	return h.view.CompletedAt(layout)
}

func (h History) Notes(
	id ident.ID,
) map[string]count.Note {
	return h.view.Notes(id.Number, id.Name)
}

func (h History) Marks(
	id ident.ID,
) count.Marks {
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

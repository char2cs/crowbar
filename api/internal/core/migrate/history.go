package migrate

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type History struct {
	home home.Home
	view ledgerView
}

func (h History) CompletedAt(
	layout int,
) bool {
	return slices.ContainsFunc(h.view.records, func(r record) bool {
		return r.Kind == kindRunEnd && r.Outcome == outcomeCompleted && layoutOf(r.To) >= layout
	})
}

func (h History) Notes(
	id ID,
) map[string]Note {
	return h.view.notes(id.Number, id.Name)
}

func (h History) Marks(
	id ID,
) Marks {
	return h.view.checkpoints(id.Number, id.Name)
}

func (h History) Backup() (
	string,
	error,
) {
	backups, err := listBackups(h.home)
	if err != nil || len(backups) == 0 {
		return "", err
	}
	return backups[len(backups)-1], nil
}

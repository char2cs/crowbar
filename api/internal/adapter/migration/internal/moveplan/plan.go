package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Moves(
	targets moveTargets,
	pending []Pending,
) (
	items []Entry,
) {
	for _, p := range pending {
		items = append(items, planMove(targets, p))
	}
	return items
}

func planMove(
	targets moveTargets,
	p Pending,
) (
	item Entry,
) {
	folder, migrated := targets.folderOf(p.Move.To)
	if !migrated {
		return Entry{Key: entitycount.SkippedMoveKeyPrefix + p.Thread.String(), Counts: migratetally.Counts{entitycount.MovesDropped: 1}}
	}
	counts := migratetally.Counts{entitycount.MovesRequested: 1}
	if p.Move.Dropped {
		counts[entitycount.LegacyMoveField] = 1
	}
	return Entry{Key: entitycount.MoveKeyPrefix + p.Thread.String(), Counts: counts, Thread: p.Thread, Folder: folder}
}

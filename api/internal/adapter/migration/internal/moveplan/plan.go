package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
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
		return Entry{Key: count.SkippedMoveKeyPrefix + p.Thread.String(), Counts: migratetally.Counts{count.MovesDropped: 1}}
	}
	counts := migratetally.Counts{count.MovesRequested: 1}
	if p.Move.Dropped {
		counts[count.LegacyMoveField] = 1
	}
	return Entry{Key: count.MoveKeyPrefix + p.Thread.String(), Counts: counts, Thread: p.Thread, Folder: folder}
}

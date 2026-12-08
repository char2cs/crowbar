package migration

import "github.com/char2cs/crowbar/api/internal/core/migrate"

func planMoves(
	targets moveTargets,
	pending []movePending,
) (
	items []moveEntry,
) {
	for _, p := range pending {
		items = append(items, planMove(targets, p))
	}
	return items
}

func planMove(
	targets moveTargets,
	p movePending,
) (
	item moveEntry,
) {
	folder, migrated := targets.folderOf(p.move.To)
	if !migrated {
		return moveEntry{key: skippedMoveKeyPrefix + p.thread.String(), counts: migrate.Counts{countMovesDropped: 1}}
	}
	counts := migrate.Counts{countMovesRequested: 1}
	if p.move.dropped {
		counts[countLegacyMoveField] = 1
	}
	return moveEntry{key: moveKeyPrefix + p.thread.String(), counts: counts, thread: p.thread, folder: folder}
}

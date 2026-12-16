package migration

import "github.com/char2cs/crowbar/api/internal/core/migrate"

const countRehung = "rehung"

func withRehung(
	counts migrate.Counts,
	row LegacyRow,
) (
	marked migrate.Counts,
) {
	if row.Fate != FateRehungToRoot {
		return counts
	}
	marked = migrate.Counts{countRehung: 1}
	marked.Add(counts)
	return marked
}

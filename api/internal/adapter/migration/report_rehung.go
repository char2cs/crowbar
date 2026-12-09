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

func rehungBefore(
	before LegacySnapshot,
) (
	rehung int64,
) {
	for _, row := range before.Rows {
		if row.Fate == FateRehungToRoot && !hiddenByDesign(row.Class) {
			rehung++
		}
	}
	return rehung
}

func hiddenByDesign(
	class LegacyClass,
) (
	hidden bool,
) {
	return class == ClassHomeWorkspace || class == ClassDefaultCheckout
}

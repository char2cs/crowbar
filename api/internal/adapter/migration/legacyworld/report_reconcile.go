package legacyworld

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func reconcile(
	counts migratetally.Counts,
	before snapshot.Snapshot,
) error {
	accounted := sumOf(counts, labelThreads, labelTombstonedChats, labelUnplacedChats, labelDroppedChats)
	return errors.Join(
		mismatch("chats", int64(len(before.Home.Chats)), accounted),
		mismatch("re-hung", rehungBefore(before), counts[labelRehung]),
		mismatch("placements", counts[labelThreads], counts[labelPlacements]),
		mismatch("orphan Spaces", shownOutsideRepos(before), counts[labelRepoSpaces]),
	)
}

func mismatch(
	subject string,
	before int64,
	after int64,
) error {
	if before == after {
		return nil
	}
	return ReportMismatch{Subject: subject, Before: before, After: after}
}

func rehungBefore(
	before snapshot.Snapshot,
) (
	rehung int64,
) {
	for _, entry := range before.Rows {
		if entry.Fate == row.FateRehungToRoot && !hiddenByDesign(entry.Class) {
			rehung++
		}
	}
	return rehung
}

func hiddenByDesign(
	class row.Class,
) bool {
	return class == row.ClassHomeWorkspace || class == row.ClassDefaultCheckout
}

func shownOutsideRepos(
	before snapshot.Snapshot,
) (
	shownCount int64,
) {
	for _, entry := range before.Rows {
		if entry.Class == row.ClassRepoOutsidePath && shown(entry.Fate) {
			shownCount++
		}
	}
	return shownCount
}

func shown(
	fate row.Fate,
) bool {
	return fate == row.FatePlaced || fate == row.FateRehungToRoot
}

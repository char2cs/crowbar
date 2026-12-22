package legacyworld

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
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
		if entry.Fate == snapshot.FateRehungToRoot && !hiddenByDesign(entry.Class) {
			rehung++
		}
	}
	return rehung
}

func hiddenByDesign(
	class snapshot.Class,
) bool {
	return class == snapshot.ClassHomeWorkspace || class == snapshot.ClassDefaultCheckout
}

func shownOutsideRepos(
	before snapshot.Snapshot,
) (
	shownCount int64,
) {
	for _, entry := range before.Rows {
		if entry.Class == snapshot.ClassRepoOutsidePath && shown(entry.Fate) {
			shownCount++
		}
	}
	return shownCount
}

func shown(
	fate snapshot.Fate,
) bool {
	return fate == snapshot.FatePlaced || fate == snapshot.FateRehungToRoot
}

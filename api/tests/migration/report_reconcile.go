package migration

import (
	"errors"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func reconcile(
	counts migrate.Counts,
	before legacy.LegacySnapshot,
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
	before legacy.LegacySnapshot,
) (
	rehung int64,
) {
	for _, row := range before.Rows {
		if row.Fate == legacy.FateRehungToRoot && !hiddenByDesign(row.Class) {
			rehung++
		}
	}
	return rehung
}

func hiddenByDesign(
	class legacy.LegacyClass,
) bool {
	return class == legacy.ClassHomeWorkspace || class == legacy.ClassDefaultCheckout
}

func shownOutsideRepos(
	before legacy.LegacySnapshot,
) (
	shownCount int64,
) {
	for _, row := range before.Rows {
		if row.Class == legacy.ClassRepoOutsidePath && shown(row.Fate) {
			shownCount++
		}
	}
	return shownCount
}

func shown(
	fate legacy.LegacyFate,
) bool {
	return fate == legacy.FatePlaced || fate == legacy.FateRehungToRoot
}

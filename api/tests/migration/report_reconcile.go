package migration

import (
	"errors"
	"fmt"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

var ErrReportMismatch = errors.New("migration: the report does not match the legacy home")

type ReportMismatch struct {
	Subject string
	Before  int64
	After   int64
}

func (m ReportMismatch) Error() string {
	return fmt.Sprintf("%s: %d before the migration, %d after", m.Subject, m.Before, m.After)
}

func (m ReportMismatch) Unwrap() error {
	return ErrReportMismatch
}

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

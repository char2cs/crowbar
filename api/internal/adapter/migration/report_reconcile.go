package migration

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	subjectRehung       = "re-hung"
	subjectChats        = "chats"
	subjectPlacements   = "placements"
	subjectOrphanSpaces = "orphan Spaces"
)

func reconcile(
	counts migrate.Counts,
	before LegacySnapshot,
) error {
	accounted := counts[countThreads] + counts[countTombstonedChats] + counts[countUnplacedChats] + counts[countDroppedChats]
	return errors.Join(
		mismatch(subjectChats, int64(len(before.Home.Chats)), accounted),
		mismatch(subjectRehung, rehungBefore(before), counts[countRehung]),
		mismatch(subjectPlacements, counts[countThreads], counts[countPlacements]),
		mismatch(subjectOrphanSpaces, shownOutsideRepos(before), counts[countRepoSpaces]),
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

func shownOutsideRepos(
	before LegacySnapshot,
) (
	shownCount int64,
) {
	for _, row := range before.Rows {
		if row.Class == ClassRepoOutsidePath && shown(row.Fate) {
			shownCount++
		}
	}
	return shownCount
}

package world

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	labelThreads            = "threads"
	labelPlacements         = "placements"
	labelRehung             = "rehung"
	labelFlattened          = "flattened"
	labelSkipped            = "skipped"
	labelTombstonedChats    = "tombstoned_chats"
	labelUnplacedChats      = "unplaced_chats"
	labelDroppedChats       = "dropped_chats"
	labelRepoFolders        = "repo_folders"
	labelPathFolders        = "worktree_folders"
	labelPlaceholderFolders = "placeholder_folders"
	labelUserFolders        = "user_folders"
	labelUnknownShape       = "unknown_shapes"
	labelDeletingProjects   = "deleting_projects"
	labelDeletingRepos      = "deleting_repos"
	labelDiscards           = "discards"
	labelRepoSpaces         = "repo_spaces"
	labelPendingMoves       = "pending-moves"
)

type ReportCounts struct {
	Threads            int64
	Folders            int64
	Placements         int64
	Rehung             int64
	Skipped            int64
	Flattened          int64
	InterruptedDeletes int64
	OrphanSpaces       int64
	PendingMoves       int64
}

func reportCountsOf(
	counts tally.Counts,
	before snapshot.Snapshot,
) (
	report ReportCounts,
	err error,
) {
	report = ReportCounts{
		Threads:            counts[labelThreads],
		Folders:            sumOf(counts, labelRepoFolders, labelPathFolders, labelPlaceholderFolders, labelUserFolders, labelUnknownShape),
		Placements:         counts[labelPlacements],
		Rehung:             counts[labelRehung],
		Skipped:            sumOf(counts, labelSkipped, labelTombstonedChats, labelUnplacedChats, labelDroppedChats),
		Flattened:          counts[labelFlattened],
		InterruptedDeletes: sumOf(counts, labelDeletingProjects, labelDeletingRepos, labelDiscards),
		OrphanSpaces:       counts[labelRepoSpaces],
		PendingMoves:       counts[labelPendingMoves],
	}
	return report, reconcile(counts, before)
}

func sumOf(
	counts tally.Counts,
	labels ...string,
) (
	total int64,
) {
	for _, label := range labels {
		total += counts[label]
	}
	return total
}

func (w World) ReportCounts(
	counts tally.Counts,
) (
	ReportCounts,
	error,
) {
	return reportCountsOf(counts, w.snapshot)
}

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

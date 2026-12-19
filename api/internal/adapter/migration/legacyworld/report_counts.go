package legacyworld

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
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
	counts migrate.Counts,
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
	counts migrate.Counts,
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
	counts migrate.Counts,
) (
	ReportCounts,
	error,
) {
	return reportCountsOf(counts, w.snapshot)
}

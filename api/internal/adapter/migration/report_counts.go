package migration

import "github.com/char2cs/crowbar/api/internal/core/migrate"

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

func ReportCountsOf(
	counts migrate.Counts,
	before LegacySnapshot,
) (
	report ReportCounts,
	err error,
) {
	report = ReportCounts{
		Threads:            counts[countThreads],
		Folders:            foldersOf(counts),
		Placements:         counts[countPlacements],
		Rehung:             int64(before.FateCounts()[FateRehungToRoot]),
		Skipped:            skippedOf(counts),
		Flattened:          counts[countFlattened],
		InterruptedDeletes: counts[countDeletingProjects] + counts[countDeletingRepos] + counts[countDiscards],
		OrphanSpaces:       counts[countRepoSpaces],
		PendingMoves:       counts[handoffMoves],
	}
	return report, reconcile(counts, before)
}

func skippedOf(
	counts migrate.Counts,
) (
	skipped int64,
) {
	for _, label := range skipLabels() {
		skipped += counts[label]
	}
	return skipped
}

func skipLabels() (
	labels []string,
) {
	return []string{countSkipped, countTombstonedChats, countUnplacedChats, countDroppedChats}
}

func foldersOf(
	counts migrate.Counts,
) (
	folders int64,
) {
	for _, label := range []string{
		countRepoFolders, countPathFolders, countPlaceholderFolders, countUserFolders, countUnknownShape,
	} {
		folders += counts[label]
	}
	return folders
}

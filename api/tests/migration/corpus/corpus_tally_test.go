package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/stretchr/testify/require"
)

func TestTallyReportsEveryRowTableShape(t *testing.T) {
	t.Parallel()
	_, counts := probe.Small(t)
	require.Equal(t, plan.Counts{
		Spaces:             5,
		DeletingSpaces:     1,
		OutsidePathRepos:   1,
		Repos:              7,
		DeletingRepos:      1,
		IconedRepos:        2,
		UserFolders:        3,
		DefaultCheckouts:   7,
		Worktrees:          counts.Worktrees,
		ImportLocked:       1,
		HeldPlaceholders:   2,
		UnheldPlaceholders: 2,
		Tombstones:         2,
		HiddenTombstones:   1,
		Flattened:          1,
		Detached:           1,
		Rehung:             2,
		DroppedOrphans:     1,
		UnknownShapes:      1,
		Folders:            counts.Repos + counts.Worktrees + 2 + 2 + 1,
		Threads:            probe.SmallThreads,
		Placements:         probe.SmallThreads,
		Skipped:            4,
		Unplaced:           1,
		NestedChats:        counts.NestedChats,
		TerminalThreads:    2,
		PendingBranchOuts:  1,
		PendingMoves:       1,
		HandOffs:           7,
		FailedOperations:   3,
		DroppedOperations:  3,
		ReviewThreads:      counts.ReviewThreads,
		ViewedMarks:        2 * counts.ReviewThreads,
		Attachments:        1,
		RelayFiles:         1,
		PromptFiles:        1,
		TerminalBuffers:    2,
	}, counts)
	require.Positive(t, counts.ReviewThreads)
}

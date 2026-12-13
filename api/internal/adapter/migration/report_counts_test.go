package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func reportBefore() LegacySnapshot {
	return LegacySnapshot{
		Home: LegacyHome{Chats: []LegacyChat{{ID: "c1"}, {ID: "c2"}, {ID: "c3"}, {ID: "c4"}, {ID: "c5"}}},
		Rows: []LegacyRow{
			{ID: "c1", Class: ClassChat, Fate: FatePlaced},
			{ID: "c2", Class: ClassChat, Fate: FateRehungToRoot},
			{ID: "r1", Class: ClassRepoOutsidePath, Fate: FateRehungToRoot},
			{ID: "r2", Class: ClassRepoOutsidePath, Fate: FateDroppedOrphan},
		},
	}
}

func reportAfter() migrate.Counts {
	return migrate.Counts{
		"threads":             3,
		"rehung":              2,
		"placements":          3,
		"tombstoned_chats":    1,
		"dropped_chats":       1,
		"repo_folders":        2,
		"worktree_folders":    4,
		"placeholder_folders": 1,
		"detached_folders":    1,
		"user_folders":        2,
		"unknown_shapes":      1,
		"flattened":           2,
		"skipped":             3,
		"deleting_projects":   1,
		"deleting_repos":      1,
		"discards":            1,
		"repo_spaces":         1,
		"pending-moves":       2,
	}
}

func TestReportOf_ListsEveryCountTheMigrationWrote(t *testing.T) {
	got, err := ReportCountsOf(reportAfter(), reportBefore())

	require.NoError(t, err)
	assert.Equal(t, ReportCounts{
		Threads:            3,
		Folders:            10,
		Placements:         3,
		Rehung:             2,
		Skipped:            5,
		Flattened:          2,
		InterruptedDeletes: 3,
		OrphanSpaces:       1,
		PendingMoves:       2,
	}, got)
}

func TestReportOf_AnEmptyHomeReportsZeros(t *testing.T) {
	got, err := ReportCountsOf(migrate.Counts{}, LegacySnapshot{})

	require.NoError(t, err)
	assert.Equal(t, ReportCounts{}, got)
}

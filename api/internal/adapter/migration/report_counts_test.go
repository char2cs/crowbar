package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func reportBefore() migration.LegacySnapshot {
	return migration.LegacySnapshot{
		Home: migration.LegacyHome{Chats: []migration.LegacyChat{{ID: "c1"}, {ID: "c2"}, {ID: "c3"}, {ID: "c4"}, {ID: "c5"}}},
		Rows: []migration.LegacyRow{
			{ID: "c1", Class: migration.ClassChat, Fate: migration.FatePlaced},
			{ID: "c2", Class: migration.ClassChat, Fate: migration.FateRehungToRoot},
			{ID: "r1", Class: migration.ClassRepoOutsidePath, Fate: migration.FateRehungToRoot},
			{ID: "r2", Class: migration.ClassRepoOutsidePath, Fate: migration.FateDroppedOrphan},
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
	got, err := migration.ReportCountsOf(reportAfter(), reportBefore())

	require.NoError(t, err)
	assert.Equal(t, migration.ReportCounts{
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
	got, err := migration.ReportCountsOf(migrate.Counts{}, migration.LegacySnapshot{})

	require.NoError(t, err)
	assert.Equal(t, migration.ReportCounts{}, got)
}

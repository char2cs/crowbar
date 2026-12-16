package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestReportOf_ListsEveryCountTheMigrationWrote(t *testing.T) {
	before := legacy.LegacySnapshot{
		Home: legacy.LegacyHome{Chats: []legacy.LegacyChat{{ID: "c1"}, {ID: "c2"}}},
		Rows: []legacy.LegacyRow{
			{ID: "c1", Class: legacy.ClassChat, Fate: legacy.FatePlaced},
			{ID: "c2", Class: legacy.ClassChat, Fate: legacy.FateRehungToRoot},
		},
	}
	after := migrate.Counts{
		"threads": 2, "rehung": 1, "placements": 2, "repo_folders": 2, "user_folders": 1,
		"skipped": 3, "flattened": 2, "deleting_projects": 1, "deleting_repos": 2, "discards": 1,
		"repo_spaces": 0, "pending-moves": 2,
	}

	got, err := ReportCountsOf(after, before)

	require.NoError(t, err)
	assert.Equal(t, ReportCounts{
		Threads:            2,
		Folders:            3,
		Placements:         2,
		Rehung:             1,
		Skipped:            3,
		Flattened:          2,
		InterruptedDeletes: 4,
		OrphanSpaces:       0,
		PendingMoves:       2,
	}, got)
}

func TestReportOf_AnEmptyHomeReportsZeros(t *testing.T) {
	got, err := ReportCountsOf(migrate.Counts{}, legacy.LegacySnapshot{})

	require.NoError(t, err)
	assert.Equal(t, ReportCounts{}, got)
}

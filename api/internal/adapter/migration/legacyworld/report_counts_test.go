package legacyworld

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestReportOf_ListsEveryCountTheMigrationWrote(t *testing.T) {
	before := snapshot.Snapshot{
		Home: snapshot.Home{Chats: []chat.Chat{{ID: "c1"}, {ID: "c2"}}},
		Rows: []row.Row{
			{ID: "c1", Class: row.ClassChat, Fate: row.FatePlaced},
			{ID: "c2", Class: row.ClassChat, Fate: row.FateRehungToRoot},
		},
	}
	after := migratetally.Counts{
		"threads": 2, "rehung": 1, "placements": 2, "repo_folders": 2, "user_folders": 1,
		"skipped": 3, "flattened": 2, "deleting_projects": 1, "deleting_repos": 2, "discards": 1,
		"repo_spaces": 0, "pending-moves": 2,
	}

	got, err := reportCountsOf(after, before)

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
	got, err := reportCountsOf(migratetally.Counts{}, snapshot.Snapshot{})

	require.NoError(t, err)
	assert.Equal(t, ReportCounts{}, got)
}

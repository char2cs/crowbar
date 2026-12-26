package world

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestReportOf_ListsEveryCountTheMigrationWrote(t *testing.T) {
	before := snapshot.Snapshot{
		Home: snapshot.Home{Chats: []tree.Chat{{ID: "c1"}, {ID: "c2"}}},
		Rows: []snapshot.Row{
			{ID: "c1", Class: snapshot.ClassChat, Fate: snapshot.FatePlaced},
			{ID: "c2", Class: snapshot.ClassChat, Fate: snapshot.FateRehungToRoot},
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

func reportBefore() snapshot.Snapshot {
	return snapshot.Snapshot{
		Home: snapshot.Home{Chats: []tree.Chat{{ID: "c1"}, {ID: "c2"}, {ID: "c3"}, {ID: "c4"}, {ID: "c5"}}},
		Rows: []snapshot.Row{
			{ID: "c1", Class: snapshot.ClassChat, Fate: snapshot.FatePlaced},
			{ID: "c2", Class: snapshot.ClassChat, Fate: snapshot.FateRehungToRoot},
			{ID: "r1", Class: snapshot.ClassRepoOutsidePath, Fate: snapshot.FateRehungToRoot},
			{ID: "r2", Class: snapshot.ClassRepoOutsidePath, Fate: snapshot.FateDroppedOrphan},
		},
	}
}

func reportAfter() migratetally.Counts {
	return migratetally.Counts{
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

func TestReportOf_RefusesACountThatDoesNotMatchTheLegacyHome(t *testing.T) {
	tests := []struct {
		name    string
		change  func(migratetally.Counts)
		subject string
		before  int64
		after   int64
	}{
		{"a chat is unaccounted for", func(c migratetally.Counts) { c["dropped_chats"] = 0 }, "chats", 5, 4},
		{"a re-hung row is lost", func(c migratetally.Counts) { c["rehung"] = 1 }, "re-hung", 2, 1},
		{"a placement is missing", func(c migratetally.Counts) { c["placements"] = 2 }, "placements", 3, 2},
		{"an orphan Space is not written", func(c migratetally.Counts) { c["repo_spaces"] = 0 }, "orphan Spaces", 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counts := reportAfter()
			tt.change(counts)

			_, err := reportCountsOf(counts, reportBefore())

			require.ErrorIs(t, err, ErrReportMismatch)
			var got ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, ReportMismatch{Subject: tt.subject, Before: tt.before, After: tt.after}, got)
		})
	}
}

func TestReportOf_NamesEveryMismatchAtOnce(t *testing.T) {
	counts := reportAfter()
	counts["placements"] = 1
	counts["repo_spaces"] = 0

	_, err := reportCountsOf(counts, reportBefore())

	require.ErrorContains(t, err, "placements: 3 before the migration, 1 after")
	require.ErrorContains(t, err, "orphan Spaces: 1 before the migration, 0 after")
}

func reHungRow(
	class snapshot.Class,
) snapshot.Snapshot {
	return snapshot.Snapshot{Rows: []snapshot.Row{
		{ID: "x", Class: class, Fate: snapshot.FateRehungToRoot},
	}}
}

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	for _, class := range []snapshot.Class{
		snapshot.ClassChat, snapshot.ClassUserFolder, snapshot.ClassDeletedWorkspace,
	} {
		t.Run(string(class), func(t *testing.T) {
			_, err := reportCountsOf(migratetally.Counts{"rehung": 1}, reHungRow(class))

			require.NoError(t, err)
		})
	}
}

func TestReportOf_LeavesOutReHungRowsHiddenByDesign(t *testing.T) {
	for _, class := range []snapshot.Class{snapshot.ClassHomeWorkspace, snapshot.ClassDefaultCheckout} {
		t.Run(string(class), func(t *testing.T) {
			_, err := reportCountsOf(migratetally.Counts{"rehung": 1}, reHungRow(class))

			var got ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, ReportMismatch{Subject: "re-hung", Before: 0, After: 1}, got)
		})
	}
}

func TestReportMismatch_NamesTheSubjectAndBothCounts(t *testing.T) {
	m := ReportMismatch{Subject: "chats", Before: 5, After: 4}

	require.EqualError(t, m, "chats: 5 before the migration, 4 after")
	require.ErrorIs(t, m, ErrReportMismatch)
}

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

func reportBefore() snapshot.Snapshot {
	return snapshot.Snapshot{
		Home: snapshot.Home{Chats: []chat.Chat{{ID: "c1"}, {ID: "c2"}, {ID: "c3"}, {ID: "c4"}, {ID: "c5"}}},
		Rows: []row.Row{
			{ID: "c1", Class: row.ClassChat, Fate: row.FatePlaced},
			{ID: "c2", Class: row.ClassChat, Fate: row.FateRehungToRoot},
			{ID: "r1", Class: row.ClassRepoOutsidePath, Fate: row.FateRehungToRoot},
			{ID: "r2", Class: row.ClassRepoOutsidePath, Fate: row.FateDroppedOrphan},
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
	class row.Class,
) snapshot.Snapshot {
	return snapshot.Snapshot{Rows: []row.Row{
		{ID: "x", Class: class, Fate: row.FateRehungToRoot},
	}}
}

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	for _, class := range []row.Class{
		row.ClassChat, row.ClassUserFolder, row.ClassDeletedWorkspace,
	} {
		t.Run(string(class), func(t *testing.T) {
			_, err := reportCountsOf(migratetally.Counts{"rehung": 1}, reHungRow(class))

			require.NoError(t, err)
		})
	}
}

func TestReportOf_LeavesOutReHungRowsHiddenByDesign(t *testing.T) {
	for _, class := range []row.Class{row.ClassHomeWorkspace, row.ClassDefaultCheckout} {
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

package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestReportOf_RefusesACountThatDoesNotMatchTheLegacyHome(t *testing.T) {
	tests := []struct {
		name    string
		change  func(migrate.Counts)
		subject string
		before  int64
		after   int64
	}{
		{"a chat is unaccounted for", func(c migrate.Counts) { c["dropped_chats"] = 0 }, "chats", 5, 4},
		{"a re-hung row is lost", func(c migrate.Counts) { c["rehung"] = 1 }, "re-hung", 2, 1},
		{"a placement is missing", func(c migrate.Counts) { c["placements"] = 2 }, "placements", 3, 2},
		{"an orphan Space is not written", func(c migrate.Counts) { c["repo_spaces"] = 0 }, "orphan Spaces", 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counts := reportAfter()
			tt.change(counts)

			_, err := ReportCountsOf(counts, reportBefore())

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

	_, err := ReportCountsOf(counts, reportBefore())

	require.ErrorContains(t, err, "placements: 3 before the migration, 1 after")
	require.ErrorContains(t, err, "orphan Spaces: 1 before the migration, 0 after")
}

func reHungRow(
	class legacy.LegacyClass,
) legacy.LegacySnapshot {
	return legacy.LegacySnapshot{Rows: []legacy.LegacyRow{
		{ID: "x", Class: class, Fate: legacy.FateRehungToRoot},
	}}
}

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	for _, class := range []legacy.LegacyClass{
		legacy.ClassChat, legacy.ClassUserFolder, legacy.ClassDeletedWorkspace,
	} {
		t.Run(string(class), func(t *testing.T) {
			_, err := ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

			require.NoError(t, err)
		})
	}
}

func TestReportOf_LeavesOutReHungRowsHiddenByDesign(t *testing.T) {
	for _, class := range []legacy.LegacyClass{legacy.ClassHomeWorkspace, legacy.ClassDefaultCheckout} {
		t.Run(string(class), func(t *testing.T) {
			_, err := ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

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

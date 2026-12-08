package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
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

			_, err := migration.ReportCountsOf(counts, reportBefore())

			require.ErrorIs(t, err, migration.ErrReportMismatch)
			var got migration.ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, migration.ReportMismatch{Subject: tt.subject, Before: tt.before, After: tt.after}, got)
		})
	}
}

func TestReportOf_NamesEveryMismatchAtOnce(t *testing.T) {
	counts := reportAfter()
	counts["placements"] = 1
	counts["repo_spaces"] = 0

	_, err := migration.ReportCountsOf(counts, reportBefore())

	require.ErrorContains(t, err, "placements: 3 before the migration, 1 after")
	require.ErrorContains(t, err, "orphan Spaces: 1 before the migration, 0 after")
}

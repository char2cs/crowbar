package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func reHungRow(
	class migration.LegacyClass,
) migration.LegacySnapshot {
	return migration.LegacySnapshot{Rows: []migration.LegacyRow{
		{ID: "x", Class: class, Fate: migration.FateRehungToRoot},
	}}
}

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	for _, class := range []migration.LegacyClass{
		migration.ClassChat, migration.ClassUserFolder, migration.ClassDeletedWorkspace,
	} {
		t.Run(string(class), func(t *testing.T) {
			_, err := migration.ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

			require.NoError(t, err)
		})
	}
}

func TestReportOf_LeavesOutReHungRowsHiddenByDesign(t *testing.T) {
	for _, class := range []migration.LegacyClass{migration.ClassHomeWorkspace, migration.ClassDefaultCheckout} {
		t.Run(string(class), func(t *testing.T) {
			_, err := migration.ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

			var got migration.ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, migration.ReportMismatch{Subject: "re-hung", Before: 0, After: 1}, got)
		})
	}
}

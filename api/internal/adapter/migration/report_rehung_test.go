package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func reHungRow(
	class LegacyClass,
) LegacySnapshot {
	return LegacySnapshot{Rows: []LegacyRow{
		{ID: "x", Class: class, Fate: FateRehungToRoot},
	}}
}

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	for _, class := range []LegacyClass{
		ClassChat, ClassUserFolder, ClassDeletedWorkspace,
	} {
		t.Run(string(class), func(t *testing.T) {
			_, err := ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

			require.NoError(t, err)
		})
	}
}

func TestReportOf_LeavesOutReHungRowsHiddenByDesign(t *testing.T) {
	for _, class := range []LegacyClass{ClassHomeWorkspace, ClassDefaultCheckout} {
		t.Run(string(class), func(t *testing.T) {
			_, err := ReportCountsOf(migrate.Counts{"rehung": 1}, reHungRow(class))

			var got ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, ReportMismatch{Subject: "re-hung", Before: 0, After: 1}, got)
		})
	}
}

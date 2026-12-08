package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestReportOf_CountsEveryReHungRowTheMigrationCarries(t *testing.T) {
	tests := []struct {
		name    string
		class   migration.LegacyClass
		carried bool
	}{
		{"a chat is carried", migration.ClassChat, true},
		{"a user folder is carried", migration.ClassUserFolder, true},
		{"a deleted workspace is carried", migration.ClassDeletedWorkspace, true},
		{"a home workspace is hidden by design", migration.ClassHomeWorkspace, false},
		{"a merged default checkout is hidden by design", migration.ClassDefaultCheckout, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := migration.LegacySnapshot{Rows: []migration.LegacyRow{
				{ID: "x", Class: tt.class, Fate: migration.FateRehungToRoot},
			}}

			_, err := migration.ReportCountsOf(migrate.Counts{"rehung": 1}, before)

			if tt.carried {
				require.NoError(t, err)
				return
			}
			var got migration.ReportMismatch
			require.ErrorAs(t, err, &got)
			assert.Equal(t, migration.ReportMismatch{Subject: "re-hung", Before: 0, After: 1}, got)
		})
	}
}

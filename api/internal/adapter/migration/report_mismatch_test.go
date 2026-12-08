package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
)

func TestReportMismatch_NamesTheSubjectAndBothCounts(t *testing.T) {
	m := migration.ReportMismatch{Subject: "chats", Before: 5, After: 4}

	require.EqualError(t, m, "chats: 5 before the migration, 4 after")
	require.ErrorIs(t, m, migration.ErrReportMismatch)
}

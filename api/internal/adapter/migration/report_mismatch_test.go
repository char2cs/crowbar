package migration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReportMismatch_NamesTheSubjectAndBothCounts(t *testing.T) {
	m := ReportMismatch{Subject: "chats", Before: 5, After: 4}

	require.EqualError(t, m, "chats: 5 before the migration, 4 after")
	require.ErrorIs(t, m, ErrReportMismatch)
}

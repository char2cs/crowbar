package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReportMismatch(t *testing.T) {
	err := ReportMismatch{Subject: "chats", Before: 3, After: 2}

	assert.EqualError(t, err, "chats: 3 before the migration, 2 after")
	assert.ErrorIs(t, err, ErrReportMismatch)
}

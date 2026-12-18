package pendingfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/pendingfix"
)

func TestOperationOn_MissesWhenNothingWasWritten(t *testing.T) {
	_, found := pendingfix.OperationOn(pendingfix.NewRecordedPending(), "s", "f")

	assert.False(t, found)
}

func TestPendingLegacyHome_MarksOneProjectDeleting(t *testing.T) {
	home := pendingfix.PendingLegacyHome(t.TempDir())

	deleting := 0
	for _, p := range home.Projects {
		if p.Deleting {
			deleting++
		}
	}
	assert.Equal(t, 1, deleting)
}

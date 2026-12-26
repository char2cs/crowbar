package marker_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
)

func TestIsKind(t *testing.T) {
	for _, kind := range []string{
		marker.SessionChanged, marker.SessionConflict, marker.DeadLetter, marker.CompactionStarted,
		marker.CompactionEnded, marker.Stopped, marker.ProviderSwitched, marker.ModelChanged,
		marker.EffortChanged, marker.Notification, marker.Warning, marker.Unreadable, marker.FromRecord,
	} {
		assert.True(t, marker.IsKind(kind), kind)
	}
	assert.False(t, marker.IsKind(""))
	assert.False(t, marker.IsKind("shouting"))
}

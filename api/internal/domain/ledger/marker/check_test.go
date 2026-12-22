package marker_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestCheck(t *testing.T) {
	kinds := map[string]bool{"": false, "shouting": false, "weather": false}
	for _, kind := range []string{
		marker.SessionChanged, marker.SessionConflict, marker.DeadLetter,
		marker.CompactionStarted, marker.CompactionEnded, marker.Stopped,
		marker.ProviderSwitched, marker.ModelChanged, marker.EffortChanged,
		marker.Notification, marker.Warning, marker.Unreadable, marker.FromRecord,
	} {
		kinds[kind] = true
	}
	for kind, ok := range kinds {
		entry, err := row.NewRow(row.KindMarker, "", "", marker.Marker{Kind: kind, Detail: "S2"})
		require.NoError(t, err)
		assert.Equal(t, ok, marker.Check(entry) == nil, kind)
	}
}

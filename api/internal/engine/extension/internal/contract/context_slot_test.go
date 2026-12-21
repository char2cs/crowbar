package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestSlotContext(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
	}{
		{name: "pulled slot is an event origin", origin: mustOrigin(t, origin.KindEvent, "slot")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Slot(sampleCall())

			require.NoError(t, err)
			require.Equal(t, tt.origin, built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, epoch().Add(ceiling.SlotHardStop), built.Deadline)
			require.Equal(t, "space-1", built.SpaceID)
			require.Equal(t, "/work", built.SpaceRoot)
		})
	}
}

package interopport_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
)

func TestLaneOf(t *testing.T) {
	tests := []struct {
		name   string
		origin event.Origin
		want   interopport.InteropLane
	}{
		{name: "user", origin: event.UserOrigin(), want: interopport.InteropUserLane},
		{name: "agent", origin: mustOrigin(t, event.OriginKindAgent, "claude"), want: interopport.InteropUserLane},
		{name: "event", origin: mustOrigin(t, event.OriginKindEvent, "thread.opened"), want: interopport.InteropBackgroundLane},
		{name: "page", origin: mustOrigin(t, event.OriginKindPage, "view"), want: interopport.InteropBackgroundLane},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, interopport.LaneOf(tt.origin))
		})
	}
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	source, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return source
}

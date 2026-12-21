package interopport_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
)

func TestLaneOf(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
		want   interopport.InteropLane
	}{
		{name: "user", origin: origin.User(), want: interopport.InteropUserLane},
		{name: "agent", origin: mustOrigin(t, origin.KindAgent, "claude"), want: interopport.InteropUserLane},
		{name: "event", origin: mustOrigin(t, origin.KindEvent, "thread.opened"), want: interopport.InteropBackgroundLane},
		{name: "page", origin: mustOrigin(t, origin.KindPage, "view"), want: interopport.InteropBackgroundLane},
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
) origin.Origin {
	t.Helper()
	origin, err := origin.New(kind, name)
	require.NoError(t, err)
	return origin
}

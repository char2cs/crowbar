package slot

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"
)

func TestLaneOf(t *testing.T) {
	event, err := origin.New(origin.KindEvent, "tick")
	require.NoError(t, err)
	tests := []struct {
		name   string
		origin origin.Origin
		want   Lane
	}{
		{name: "user", origin: origin.User(), want: Foreground},
		{name: "event", origin: event, want: Background},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, LaneOf(tt.origin))
		})
	}
}

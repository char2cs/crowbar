package slot

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestLaneOf(t *testing.T) {
	event, err := domain.NewOrigin(domain.OriginKindEvent, "tick")
	require.NoError(t, err)
	tests := []struct {
		name   string
		origin domain.Origin
		want   Lane
	}{
		{name: "user", origin: domain.UserOrigin(), want: Foreground},
		{name: "event", origin: event, want: Background},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, LaneOf(tt.origin))
		})
	}
}

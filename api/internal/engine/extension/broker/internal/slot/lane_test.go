package slot

import (
	"testing"

	domainevent "github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/require"
)

func TestLaneOf(t *testing.T) {
	event, err := domainevent.NewOrigin(domainevent.OriginKindEvent, "tick")
	require.NoError(t, err)
	tests := []struct {
		name   string
		origin domainevent.Origin
		want   Lane
	}{
		{name: "user", origin: domainevent.UserOrigin(), want: Foreground},
		{name: "event", origin: event, want: Background},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, LaneOf(tt.origin))
		})
	}
}

package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"
)

func TestTimerContext(t *testing.T) {
	tests := []struct {
		name  string
		timer string
		want  string
	}{
		{name: "timer origin carries the timer id", timer: "forge-poll", want: "timer:forge-poll"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Timer(sampleCall(), tt.timer)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, origin.OriginKindEvent, tt.want), built.Origin)
			require.False(t, built.Origin.IsUser())
		})
	}
}

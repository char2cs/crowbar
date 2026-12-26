package process

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFootprintComparesEachStateWithACleanEngineInTheSameState(t *testing.T) {
	clean := footprint{running: 75, restarted: 65}
	tests := []struct {
		name   string
		loaded footprint
		want   int64
	}{
		{name: "the running engine grew more", loaded: footprint{running: 84, restarted: 71}, want: 9},
		{name: "the restarted engine grew more", loaded: footprint{running: 78, restarted: 72}, want: 7},
		{name: "no growth in either", loaded: clean, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.loaded.over(clean))
		})
	}
}

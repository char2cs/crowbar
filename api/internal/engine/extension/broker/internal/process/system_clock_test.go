package process_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
)

func TestSystemClock_After(t *testing.T) {
	tests := []struct {
		name  string
		delay time.Duration
	}{
		{"zero delay fires", 0},
		{"short delay fires", time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fired := process.SystemClock().After(tt.delay)

			require.False(t, (<-fired).IsZero())
		})
	}
}

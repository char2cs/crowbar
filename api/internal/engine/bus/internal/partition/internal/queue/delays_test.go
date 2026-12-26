package queue_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition/internal/queue"
)

func TestDelaysBackOffThroughFourSteps(t *testing.T) {
	tests := []struct {
		name string
		want []time.Duration
	}{
		{name: "schedule", want: []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 5 * time.Minute}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, queue.Delays())
		})
	}
}

package record_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
)

type stoppedThreads []string

func (s *stoppedThreads) Stop(
	_ context.Context,
	threadID string,
) error {
	*s = append(*s, threadID)
	return nil
}

func TestThreadStopper_StopsTheThreadThroughTheStopStage(t *testing.T) {
	tests := []struct {
		name    string
		bound   bool
		wantErr error
		want    stoppedThreads
	}{
		{name: "bound", bound: true, want: stoppedThreads{"t1"}},
		{name: "not yet bound", wantErr: late.ErrUnbound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stopped stoppedThreads
			err := record.NewThreadStopper(stopBinding(&stopped, tc.bound)).Stop(t.Context(), "t1")

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, stopped)
		})
	}
}

func stopBinding(
	stopped *stoppedThreads,
	bound bool,
) (
	stop *late.Late[halt.Thread],
) {
	stop = &late.Late[halt.Thread]{}
	if bound {
		stop.Bind(stopped)
	}
	return stop
}

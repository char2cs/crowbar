package record_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/record"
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
		bind    func(*late.Late[halt.Thread], halt.Thread)
		wantErr error
		want    stoppedThreads
	}{
		{name: "bound", bind: (*late.Late[halt.Thread]).Bind, want: stoppedThreads{"t1"}},
		{name: "not yet bound", bind: leaveStopUnbound, wantErr: late.ErrUnbound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stopped stoppedThreads
			var stop late.Late[halt.Thread]
			tc.bind(&stop, &stopped)

			err := record.NewThreadStopper(&stop).Stop(t.Context(), "t1")

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, stopped)
		})
	}
}

func leaveStopUnbound(
	*late.Late[halt.Thread],
	halt.Thread,
) {
}

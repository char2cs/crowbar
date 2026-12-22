package record_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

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
		{name: "not yet bound", wantErr: late.Unbound{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stopped stoppedThreads
			var stop late.Late[halt.Thread]
			if tc.bound {
				stop.Bind(&stopped)
			}

			err := record.NewThreadStopper(&stop).Stop(t.Context(), "t1")

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, stopped)
		})
	}
}

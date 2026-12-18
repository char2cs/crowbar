package phase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	threadphase "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type touchRecorder struct {
	touched []string
	ctxs    []context.Context
}

func (r *touchRecorder) Touch(
	ctx context.Context,
	threadID string,
) {
	r.touched = append(r.touched, threadID)
	r.ctxs = append(r.ctxs, ctx)
}

func TestLivePhasesEnterLeave(t *testing.T) {
	tests := []struct {
		name  string
		phase threadphase.Phase
	}{
		{"starting", threadphase.PhaseStarting},
		{"switching", threadphase.PhaseSwitching},
		{"stopping", threadphase.PhaseStopping},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := &touchRecorder{}
			phases := threadphase.NewPhases(rec)
			assert.Empty(t, phases.Of("t1"))

			leave := phases.Enter(context.Background(), "t1", tc.phase)
			assert.Equal(t, tc.phase, phases.Of("t1"))
			assert.Empty(t, phases.Of("t2"))
			assert.Equal(t, []string{"t1"}, rec.touched)

			leave()
			assert.Empty(t, phases.Of("t1"))
			assert.Equal(t, []string{"t1", "t1"}, rec.touched)
		})
	}
}

func TestLivePhasesLeaveSurvivesCanceledContext(t *testing.T) {
	rec := &touchRecorder{}
	phases := threadphase.NewPhases(rec)
	ctx, cancel := context.WithCancel(context.Background())
	leave := phases.Enter(ctx, "t1", threadphase.PhaseLive)
	cancel()
	leave()
	require.Len(t, rec.ctxs, 2)
	require.NoError(t, rec.ctxs[1].Err())
}

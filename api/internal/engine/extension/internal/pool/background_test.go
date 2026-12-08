package pool_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func (r *rig) background(
	target string,
	args ...any,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Background(context.Background(), target, eventExport, args...)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) serveBoth(
	first <-chan outcome,
	second <-chan outcome,
) (
	runs []record,
	outs []outcome,
) {
	for len(outs) < 2 {
		select {
		case rec := <-r.opener.started:
			runs = append(runs, rec)
			rec.finish <- nil
		case out := <-first:
			outs = append(outs, out)
		case out := <-second:
			outs = append(outs, out)
		}
	}
	return runs, outs
}

func TestBackgroundCallsForOneTargetShareTheirOutcome(t *testing.T) {
	r := newRig()
	running, runningDone := r.hold(pool.Background)
	first := r.background("folder-1", 1)
	second := r.background("folder-1", 2)
	finish(t, running, runningDone)

	runs, outs := r.serveBoth(first, second)

	require.NotEmpty(t, runs)
	require.LessOrEqual(t, len(runs), 2)
	for _, out := range outs {
		require.NoError(t, out.err)
		require.Equal(t, []any{eventExport}, out.results)
	}
}

func TestBackgroundCallsForOtherTargetsRunSeparately(t *testing.T) {
	r := newRig()
	running, runningDone := r.hold(pool.Background)
	first := r.background("folder-1", 1)
	second := r.background("folder-2", 2)
	finish(t, running, runningDone)

	one := <-r.opener.started
	one.finish <- nil
	two := <-r.opener.started
	two.finish <- nil

	require.NoError(t, (<-first).err)
	require.NoError(t, (<-second).err)
	require.ElementsMatch(t, [][]any{{1}, {2}}, [][]any{one.args, two.args})
}

func TestBackgroundCallReportsAdmissionFailure(t *testing.T) {
	r := newRig()
	r.opener.err = errOpen

	done := r.background("folder-1")

	require.ErrorIs(t, (<-done).err, errOpen)
}

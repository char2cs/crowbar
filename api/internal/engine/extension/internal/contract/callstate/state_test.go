package callstate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type keyedProbe struct {
	ran int
}

func (p *keyedProbe) create(
	t *testing.T,
	states *callstate.States,
) func(ctx context.Context) {
	t.Helper()
	return func(ctx context.Context) {
		_, err := states.Writes(ctx).Create(ctx, "threads.create", []byte("args"), p.run)
		require.NoError(t, err)
	}
}

func (p *keyedProbe) run(
	_ context.Context,
) (
	[]byte,
	error,
) {
	p.ran++
	return []byte("made"), nil
}

type callMarks struct {
	operation string
	prepare   bool
}

func (m *callMarks) read(
	states *callstate.States,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		m.operation = states.OpenOperation(ctx)
		m.prepare = states.InPrepare(ctx)
	}
}

type creations struct {
	seen []bool
}

func (c *creations) record(
	states *callstate.States,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		c.seen = append(c.seen, states.CreatedThread(ctx, "t-1"), states.CreatedFolder(ctx, "wt:/a"))
		states.RecordThread(ctx, "t-1")
		states.RecordFolder(ctx, "wt:/a")
		c.seen = append(c.seen, states.CreatedThread(ctx, "t-1"), states.CreatedFolder(ctx, "wt:/a"), states.CreatedThread(ctx, "t-2"))
	}
}

type ordinals struct {
	taken [][]int
}

func (o *ordinals) take(
	states *callstate.States,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		o.taken = append(o.taken, []int{states.NextOrdinal(ctx), states.NextOrdinal(ctx)})
	}
}

func actionInstance() *exporttest.FakeInstance {
	return &exporttest.FakeInstance{Results: []any{runtime.Result[runtime.ActionResult, runtime.Error]{}}}
}

func runAction(
	exports *export.Exports,
	built model.Context,
) error {
	_, err := exports.Action(context.Background(), "git.merge", built, "{}")
	return err
}

func runPrepare(
	exports *export.Exports,
	built model.Context,
) error {
	_, err := exports.Prepare(context.Background(), "git.branch-out-cut", built, "{}")
	return err
}

func TestCallStateReplaysKeyedWritesOnARepeatedCall(t *testing.T) {
	tests := []struct {
		name    string
		key     domain.IdempotencyKey
		wantRan int
	}{
		{name: "same key replays", key: "key-1", wantRan: 1},
		{name: "no key runs every time", key: "", wantRan: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := &keyedProbe{}
			instance := actionInstance()
			instance.Inspect = probe.create(t, callstate.NewStates())
			call := scopetest.SampleCall()
			call.IdempotencyKey = tt.key
			built := scopetest.NewContract().Action(call, domain.UserOrigin())
			exports := exporttest.NewExports(instance)

			require.NoError(t, runAction(exports, built))
			require.NoError(t, runAction(exports, built))

			require.Equal(t, tt.wantRan, probe.ran)
		})
	}
}

func TestCallStateKeepsTheOpenOperationAndPrepareMark(t *testing.T) {
	tests := []struct {
		name        string
		run         func(*export.Exports, model.Context) error
		wantPrepare bool
	}{
		{name: "an action is not a prepare", run: runAction},
		{name: "a prepare is one", run: runPrepare, wantPrepare: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marks := &callMarks{}
			instance := actionInstance()
			instance.Inspect = marks.read(callstate.NewStates())
			call := scopetest.SampleCall()
			call.Operation = "op-9"
			built := scopetest.NewContract().Action(call, domain.UserOrigin())

			require.NoError(t, tt.run(exporttest.NewExports(instance), built))

			require.Equal(t, "op-9", built.Operation)
			require.Equal(t, callMarks{operation: "op-9", prepare: tt.wantPrepare}, *marks)
		})
	}
}

func TestCallStateOpenOperationFollowsTheOperationTheCallStarts(t *testing.T) {
	states := callstate.NewStates()
	marks := &callMarks{}
	instance := actionInstance()
	instance.Inspect = func(ctx context.Context) {
		states.RecordOperation(ctx, "op-started")
		marks.read(states)(ctx)
	}

	require.NoError(t, runAction(exporttest.NewExports(instance), exporttest.UserContext(t)))

	require.Equal(t, "op-started", marks.operation)
}

func TestCallStateRemembersWhatTheCallCreated(t *testing.T) {
	made := &creations{}
	instance := actionInstance()
	instance.Inspect = made.record(callstate.NewStates())
	exports := exporttest.NewExports(instance)

	require.NoError(t, runAction(exports, exporttest.UserContext(t)))
	require.NoError(t, runAction(exports, exporttest.UserContext(t)))

	require.Equal(t, []bool{false, false, true, true, false, false, false, true, true, false}, made.seen)
}

func TestCallStateCountsInteropCallsPerCall(t *testing.T) {
	taken := &ordinals{}
	instance := actionInstance()
	instance.Inspect = taken.take(callstate.NewStates())
	exports := exporttest.NewExports(instance)

	require.NoError(t, runAction(exports, exporttest.UserContext(t)))
	require.NoError(t, runAction(exports, exporttest.UserContext(t)))

	require.Equal(t, [][]int{{0, 1}, {0, 1}}, taken.taken)
}

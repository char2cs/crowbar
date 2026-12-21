package callstate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type keyedProbe struct {
	ran int
}

func (p *keyedProbe) create(
	t *testing.T,
	states *callstate.CallStates,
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
	states *callstate.CallStates,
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
	states *callstate.CallStates,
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
	states *callstate.CallStates,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		o.taken = append(o.taken, []int{states.NextOrdinal(ctx), states.NextOrdinal(ctx)})
	}
}

func actionInstance() *fakeInstance {
	return &fakeInstance{results: []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{}}}
}

func runAction(
	exports *contract.Exports,
	built model.Context,
) error {
	_, err := exports.Action(context.Background(), "git.merge", built, "{}")
	return err
}

func runPrepare(
	exports *contract.Exports,
	built model.Context,
) error {
	_, err := exports.Prepare(context.Background(), "git.branch-out-cut", built, "{}")
	return err
}

func TestCallStateReplaysKeyedWritesOnARepeatedCall(t *testing.T) {
	tests := []struct {
		name    string
		key     idempotency.Key
		wantRan int
	}{
		{name: "same key replays", key: "key-1", wantRan: 1},
		{name: "no key runs every time", key: "", wantRan: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe := &keyedProbe{}
			instance := actionInstance()
			instance.inspect = probe.create(t, callstate.NewCallStates())
			call := sampleCall()
			call.IdempotencyKey = tt.key
			built := newContract().Action(call, origin.User())
			exports := newExports(instance)

			require.NoError(t, runAction(exports, built))
			require.NoError(t, runAction(exports, built))

			require.Equal(t, tt.wantRan, probe.ran)
		})
	}
}

func TestCallStateKeepsTheOpenOperationAndPrepareMark(t *testing.T) {
	tests := []struct {
		name        string
		run         func(*contract.Exports, model.Context) error
		wantPrepare bool
	}{
		{name: "an action is not a prepare", run: runAction},
		{name: "a prepare is one", run: runPrepare, wantPrepare: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marks := &callMarks{}
			instance := actionInstance()
			instance.inspect = marks.read(callstate.NewCallStates())
			call := sampleCall()
			call.Operation = "op-9"
			built := newContract().Action(call, origin.User())

			require.NoError(t, tt.run(newExports(instance), built))

			require.Equal(t, "op-9", built.Operation)
			require.Equal(t, callMarks{operation: "op-9", prepare: tt.wantPrepare}, *marks)
		})
	}
}

func TestCallStateOpenOperationFollowsTheOperationTheCallStarts(t *testing.T) {
	states := callstate.NewCallStates()
	marks := &callMarks{}
	instance := actionInstance()
	instance.inspect = func(ctx context.Context) {
		states.RecordOperation(ctx, "op-started")
		marks.read(states)(ctx)
	}

	require.NoError(t, runAction(newExports(instance), userContext(t)))

	require.Equal(t, "op-started", marks.operation)
}

func TestCallStateRemembersWhatTheCallCreated(t *testing.T) {
	made := &creations{}
	instance := actionInstance()
	instance.inspect = made.record(callstate.NewCallStates())
	exports := newExports(instance)

	require.NoError(t, runAction(exports, userContext(t)))
	require.NoError(t, runAction(exports, userContext(t)))

	require.Equal(t, []bool{false, false, true, true, false, false, false, true, true, false}, made.seen)
}

func TestCallStateCountsInteropCallsPerCall(t *testing.T) {
	taken := &ordinals{}
	instance := actionInstance()
	instance.inspect = taken.take(callstate.NewCallStates())
	exports := newExports(instance)

	require.NoError(t, runAction(exports, userContext(t)))
	require.NoError(t, runAction(exports, userContext(t)))

	require.Equal(t, [][]int{{0, 1}, {0, 1}}, taken.taken)
}

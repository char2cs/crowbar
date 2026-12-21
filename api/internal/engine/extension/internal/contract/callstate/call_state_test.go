package callstate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
)

type rememberedWrite struct {
	args   []byte
	result []byte
}

type memoryLedger struct {
	entries map[keyed.Key]rememberedWrite
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	_ []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, found := l.entries[key]
	return entry.result, found, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.entries[key] = rememberedWrite{args: args, result: result}
	return nil
}

func stateFor(
	ledger *memoryLedger,
	key idempotency.Key,
	operation string,
) callstate.State {
	return callstate.New(keyed.New(ledger, key), operation)
}

type testCallStateReplaysKeyedWritesOnARepeatedCallCase struct {
	name    string
	key     idempotency.Key
	wantRan int
}

func TestCallStateReplaysKeyedWritesOnARepeatedCall(t *testing.T) {
	tests := []testCallStateReplaysKeyedWritesOnARepeatedCallCase{
		{name: "same key replays", key: "key-1", wantRan: 1},
		{name: "no key runs every time", key: "", wantRan: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCallStateReplaysKeyedWritesOnARepeatedCallCase) run(
	t *testing.T,
) {
	ledger := &memoryLedger{entries: map[keyed.Key]rememberedWrite{}}
	states := callstate.NewCallStates()
	ran := 0
	run := func(
		context.Context,
	) (
		[]byte,
		error,
	) {
		ran++
		return []byte("made"), nil
	}

	for range 2 {
		ctx := callstate.WithState(context.Background(), stateFor(ledger, tt.key, ""))
		_, err := states.Call.Writes(ctx).Create(ctx, "threads.create", []byte("args"), run)
		require.NoError(t, err)
	}

	require.Equal(t, tt.wantRan, ran)
}

func TestCallStateKeepsTheOpenOperationAndPrepareMark(t *testing.T) {
	tests := []struct {
		name        string
		build       func(*memoryLedger) callstate.State
		wantPrepare bool
	}{
		{
			name:  "an action is not a prepare",
			build: func(ledger *memoryLedger) callstate.State { return stateFor(ledger, "key-1", "op-9") },
		},
		{
			name: "a prepare is one",
			build: func(ledger *memoryLedger) callstate.State {
				return callstate.NewPrepare(keyed.New(ledger, "key-1"), "op-9")
			},
			wantPrepare: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			states := callstate.NewCallStates()
			ctx := callstate.WithState(context.Background(), tt.build(&memoryLedger{entries: map[keyed.Key]rememberedWrite{}}))

			require.Equal(t, "op-9", states.Call.OpenOperation(ctx))
			require.Equal(t, tt.wantPrepare, states.Call.InPrepare(ctx))
		})
	}
}

func TestCallStateOpenOperationFollowsTheOperationTheCallStarts(t *testing.T) {
	states := callstate.NewCallStates()
	ctx := callstate.WithState(context.Background(), stateFor(&memoryLedger{entries: map[keyed.Key]rememberedWrite{}}, "key-1", ""))

	states.Operation.RecordOperation(ctx, "op-started")

	require.Equal(t, "op-started", states.Call.OpenOperation(ctx))
}

func TestCallStateRemembersWhatTheCallCreated(t *testing.T) {
	states := callstate.NewCallStates()
	ctx := callstate.WithState(context.Background(), stateFor(&memoryLedger{entries: map[keyed.Key]rememberedWrite{}}, "key-1", ""))
	before := []bool{states.Creations.CreatedThread(ctx, "t-1"), states.Creations.CreatedFolder(ctx, "wt:/a")}

	states.ThreadCreations.RecordThread(ctx, "t-1")
	states.Creations.RecordFolder(ctx, "wt:/a")
	after := []bool{states.Creations.CreatedThread(ctx, "t-1"), states.Creations.CreatedFolder(ctx, "wt:/a"), states.Creations.CreatedThread(ctx, "t-2")}

	require.Equal(t, []bool{false, false}, before)
	require.Equal(t, []bool{true, true, false}, after)
}

func TestCallStateCountsInteropCallsPerCall(t *testing.T) {
	states := callstate.NewCallStates()
	ledger := &memoryLedger{entries: map[keyed.Key]rememberedWrite{}}
	var taken [][]int

	for range 2 {
		ctx := callstate.WithState(context.Background(), stateFor(ledger, "key-1", ""))
		taken = append(taken, []int{states.Ordinals.NextOrdinal(ctx), states.Ordinals.NextOrdinal(ctx)})
	}

	require.Equal(t, [][]int{{0, 1}, {0, 1}}, taken)
}

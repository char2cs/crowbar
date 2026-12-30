package toolcall_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	replay "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/toolcall"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

var errBroken = errors.New("broken")

type manualClock struct {
	armed chan time.Duration
	fired chan time.Time
}

func (manualClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (c manualClock) After(
	delay time.Duration,
) <-chan time.Time {
	c.armed <- delay
	return c.fired
}

type limits struct {
	held []tool.Limits
	err  error
}

func (l limits) List(
	context.Context,
) (
	[]tool.Limits,
	error,
) {
	return l.held, l.err
}

type world struct {
	clock  manualClock
	waits  continuation.Table
	limits limits
}

func newWorld(
	t *testing.T,
) *world {
	t.Helper()
	clock := manualClock{armed: make(chan time.Duration, 4), fired: make(chan time.Time, 4)}
	return &world{clock: clock, waits: continuation.New(clock)}
}

func (w *world) caller() toolcall.Caller {
	records := memory.NewBackend(func(held replay.Record) string { return held.Key })
	return toolcall.New(replay.New(records, w.clock), &w.waits, w.limits)
}

func done(
	text string,
) wittypes.ToolOutcome {
	return wittypes.ToolOutcomeDone{Value: wittypes.ToolResult{Text: text}}
}

func (w *world) pending(
	t *testing.T,
) (
	wittypes.ToolOutcome,
	string,
) {
	t.Helper()
	fallback, err := json.Marshal(wittypes.ToolResult{Text: "gave up"})
	require.NoError(t, err)
	id := w.waits.Waiter.Pending(demoID, time.Hour, fallback, "")
	return wittypes.ToolOutcomePending{Value: id}, id
}

func asking(
	outcome wittypes.ToolOutcome,
	err error,
) toolcall.Ask {
	return func(
		context.Context,
	) (
		wittypes.ToolOutcome,
		error,
	) {
		return outcome, err
	}
}

func requireAnswer(
	t *testing.T,
	caller toolcall.Caller,
	ask toolcall.Ask,
	want string,
) {
	t.Helper()
	got, err := caller.Call(t.Context(), idempotency.Key("demo/act/k"), "claude", ask)
	require.NoError(t, err)
	assert.Equal(t, want, got.Text)
}

func TestSettler(t *testing.T) {
	tests := []struct {
		name  string
		check func(t *testing.T, given *world)
	}{
		{"a failed call keeps its error", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			_, err := given.caller().Call(t.Context(), "", "claude", asking(nil, errBroken))
			require.ErrorIs(t, err, errBroken)
		}},
		{"an outcome the guest may not give fails", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			_, err := given.caller().Call(t.Context(), "", "claude", asking(nil, nil))
			require.ErrorIs(t, err, fault.ErrFailed)
		}},
		{"a key is asked once and answered twice", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			caller, asked := given.caller(), 0
			ask := func(
				context.Context,
			) (
				wittypes.ToolOutcome,
				error,
			) {
				asked++
				return done("once"), nil
			}
			for range 2 {
				requireAnswer(t, caller, ask, "once")
			}
			assert.Equal(t, 1, asked)
		}},
		{"a pending call ends with what completes it", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			outcome, id := given.pending(t)
			go func() {
				<-given.clock.armed
				answer, err := json.Marshal(wittypes.ToolResult{Text: "answered"})
				assert.NoError(t, err)
				assert.NoError(t, given.waits.Settler.Complete(demoID, id, answer))
			}()

			got, err := given.caller().Call(t.Context(), "", "claude", asking(outcome, nil))

			require.NoError(t, err)
			assert.Equal(t, "answered", got.Text)
		}},
		{"a pending call waits no longer than its provider allows", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.limits.held = []tool.Limits{{ProviderID: "claude", Wait: time.Minute}}
			outcome, _ := given.pending(t)
			given.clock.fired <- time.Time{}

			got, err := given.caller().Call(t.Context(), "", "claude", asking(outcome, nil))

			require.NoError(t, err)
			assert.Equal(t, "gave up", got.Text)
			assert.Equal(t, time.Minute, <-given.clock.armed)
		}},
		{"unreadable provider limits are reported", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.limits.err = errBroken
			outcome, _ := given.pending(t)

			_, err := given.caller().Call(t.Context(), "", "claude", asking(outcome, nil))

			require.ErrorIs(t, err, errBroken)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, newWorld(t))
		})
	}
}

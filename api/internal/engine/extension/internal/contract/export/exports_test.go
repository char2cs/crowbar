package export_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestExportsRefuseAnUnexpectedGuestResult(t *testing.T) {
	tests := []struct {
		name    string
		results []any
	}{
		{name: "no result", results: nil},
		{name: "a result of another shape", results: []any{"text"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: tt.results}

			_, err := exporttest.NewExports(instance).Serve(context.Background(), "iface", "fn", "{}", exporttest.UserContext(t))

			require.ErrorIs(t, err, fault.ErrFailed)
		})
	}
}

func TestExportsPassTheRuntimeErrorThrough(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "a crash", err: runtime.ErrCPUBudget},
		{name: "a wall clock stop", err: runtime.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Err: tt.err}

			_, err := exporttest.NewExports(instance).Serve(context.Background(), "iface", "fn", "{}", exporttest.UserContext(t))

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestAction(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.ActionResult, runtime.Error]
		want   runtime.ActionResult
		is     error
	}{
		{
			name:   "value",
			result: runtime.Result[runtime.ActionResult, runtime.Error]{Ok: runtime.ActionResult{Value: "done"}},
			want:   runtime.ActionResult{Value: "done"},
		},
		{
			name:   "error",
			result: runtime.Result[runtime.ActionResult, runtime.Error]{Err: runtime.ErrorFull{}, Failed: true},
			is:     ceiling.ErrFull,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: []any{tt.result}}
			built := exporttest.UserContext(t)

			got, err := exporttest.NewExports(instance).Action(context.Background(), "git.merge", built, `{"a":1}`)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.Calls[0]
			require.Equal(t, "action", call.Export)
			require.Equal(t, "git.merge", call.Args[0])
			require.Equal(t, runtime.OriginUser{}, exporttest.WiredArg(t, call, 1).Origin)
			require.Equal(t, `{"a":1}`, call.Args[2])
		})
	}
}

func TestOnEvent(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.Unit, runtime.Error]
		is     error
	}{
		{name: "acknowledged", result: runtime.Result[runtime.Unit, runtime.Error]{}},
		{
			name:   "denied counts as an error to the caller",
			result: runtime.Result[runtime.Unit, runtime.Error]{Err: runtime.ErrorTimeout{}, Failed: true},
			is:     ceiling.ErrTimeout,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: []any{tt.result}}
			built, err := scopetest.NewContract().Event(scopetest.SampleCall(), "fs.changed")
			require.NoError(t, err)

			err = exporttest.NewExports(instance).OnEvent(context.Background(), "evt-1", "fs.changed", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.Calls, 1)
			call := instance.Calls[0]
			require.Equal(t, "on-event", call.Export)
			require.Equal(t, []any{"evt-1", "fs.changed", "{}"}, call.Args[:3])
			require.Equal(t, runtime.OriginEvent{Value: "fs.changed"}, exporttest.WiredArg(t, call, 3).Origin)
			require.Equal(t, domain.OriginKindEvent, call.Bound.Origin.Kind())
		})
	}
}

func TestActivate(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.Unit, string]
		is     error
	}{
		{name: "ok", result: runtime.Result[runtime.Unit, string]{}},
		{name: "guest says no", result: runtime.Result[runtime.Unit, string]{Err: "no repo", Failed: true}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: []any{tt.result}}
			built := exporttest.UserContext(t)

			err := exporttest.NewExports(instance).Activate(context.Background(), built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.Calls, 1)
			call := instance.Calls[0]
			require.Equal(t, "activate", call.Export)
			require.Equal(t, built, call.Bound)
			require.True(t, call.HasLimit)
			require.Equal(t, built.Deadline, call.Deadline)
			require.Equal(t, uint64(built.Deadline.UnixMilli()), exporttest.WiredArg(t, call, 0).DeadlineMs)
		})
	}
}

func TestActivateRefusesAContextWithoutOrigin(t *testing.T) {
	instance := &exporttest.FakeInstance{}

	err := exporttest.NewExports(instance).Activate(context.Background(), model.Context{})

	require.ErrorIs(t, err, fault.ErrInvalid)
	require.Empty(t, instance.Calls)
}

func TestActivatePassesTheRuntimeFailure(t *testing.T) {
	instance := &exporttest.FakeInstance{Err: runtime.ErrArgument}

	err := exporttest.NewExports(instance).Activate(context.Background(), exporttest.UserContext(t))

	require.ErrorIs(t, err, runtime.ErrArgument)
}

func TestDeactivate(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "ok"},
		{name: "runtime failure", err: runtime.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Err: tt.err}

			err := exporttest.NewExports(instance).Deactivate(context.Background())

			require.ErrorIs(t, err, tt.err)
			require.Len(t, instance.Calls, 1)
			require.Equal(t, "deactivate", instance.Calls[0].Export)
			require.Empty(t, instance.Calls[0].Args)
			require.Equal(t, scopetest.Epoch().Add(ceiling.CallWallClock), instance.Calls[0].Deadline)
		})
	}
}

func TestServeCarriesTheCallerAndItsKey(t *testing.T) {
	tests := []struct {
		name    string
		ordinal int
		key     string
	}{
		{name: "first interop call", ordinal: 0, key: "key-1/interop-0"},
		{name: "second interop call", ordinal: 1, key: "key-1/interop-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := scopetest.NewContract()
			caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
			served, _, err := c.Serve(caller, "other", tt.ordinal, scope.Chain{})
			require.NoError(t, err)
			instance := &exporttest.FakeInstance{Results: []any{runtime.Result[string, runtime.Error]{Ok: `{"ok":true}`}}}

			got, err := c.Exports(instance).Serve(context.Background(), "iface", "fn", "{}", served)

			require.NoError(t, err)
			require.Equal(t, `{"ok":true}`, got)
			call := instance.Calls[0]
			require.Equal(t, "serve", call.Export)
			wired := exporttest.WiredArg(t, call, 3)
			require.Equal(t, runtime.OriginUser{}, wired.Origin)
			require.Equal(t, "other", *wired.Caller)
			require.Equal(t, tt.key, *wired.IdempotencyKey)
		})
	}
}

func slotContexts(
	t *testing.T,
	count int,
) (
	builts []model.Context,
) {
	t.Helper()
	for range count {
		built, err := scopetest.NewContract().Slot(scopetest.SampleCall())
		require.NoError(t, err)
		builts = append(builts, built)
	}
	return builts
}

func TestSlot(t *testing.T) {
	footer := runtime.SlotItemFooter{Value: runtime.Footer{}}
	lists := [][]runtime.SlotItem{{footer}, {}}
	tests := []struct {
		name    string
		results []any
		count   int
		want    [][]runtime.SlotItem
		is      error
	}{
		{name: "one list per context", results: []any{lists}, count: 2, want: lists},
		{name: "wrong shape", results: []any{"x"}, count: 1, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: tt.results}
			builts := slotContexts(t, tt.count)

			got, err := exporttest.NewExports(instance).Slot(context.Background(), "new-thread.footer", builts)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.Calls[0]
			require.Equal(t, "slot", call.Export)
			require.Equal(t, "new-thread.footer", call.Args[0])
			require.Len(t, call.Args[1], tt.count)
			require.Equal(t, builts[0].Deadline, call.Deadline)
		})
	}
}

func TestSlotNeedsAContext(t *testing.T) {
	instance := &exporttest.FakeInstance{}

	_, err := exporttest.NewExports(instance).Slot(context.Background(), "new-thread.footer", nil)

	require.ErrorIs(t, err, fault.ErrInvalid)
	require.Empty(t, instance.Calls)
}

func TestMcpCall(t *testing.T) {
	tests := []struct {
		name   string
		result runtime.Result[runtime.ToolOutcome, runtime.Error]
		want   runtime.ToolOutcome
		is     error
	}{
		{
			name:   "pending",
			result: runtime.Result[runtime.ToolOutcome, runtime.Error]{Ok: runtime.ToolOutcomePending{Value: "wait-1"}},
			want:   runtime.ToolOutcomePending{Value: "wait-1"},
		},
		{
			name:   "error",
			result: runtime.Result[runtime.ToolOutcome, runtime.Error]{Err: runtime.ErrorCancelled{}, Failed: true},
			is:     fault.ErrCancelled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &exporttest.FakeInstance{Results: []any{tt.result}}
			built, err := scopetest.NewContract().Event(scopetest.SampleCall(), "tool")
			require.NoError(t, err)

			got, err := exporttest.NewExports(instance).McpCall(context.Background(), "get_review_scope", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.Calls[0]
			require.Equal(t, "mcp-call", call.Export)
			require.Equal(t, []any{"get_review_scope", "{}"}, call.Args[:2])
		})
	}
}

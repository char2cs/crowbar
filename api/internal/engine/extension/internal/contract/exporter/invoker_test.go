package exporter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type recordedCall struct {
	export   string
	args     []any
	bound    model.Context
	wasBound bool
	deadline time.Time
	hasLimit bool
}

type fakeInstance struct {
	calls   []recordedCall
	results []any
	err     error
	inspect func(ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{export: export, args: args}
	call.bound, call.wasBound = bound.Bound(ctx)
	call.deadline, call.hasLimit = ctx.Deadline()
	f.calls = append(f.calls, call)
	if f.inspect != nil {
		f.inspect(ctx)
	}
	return f.results, f.err
}

func (f *fakeInstance) Usage() guest.Usage { return guest.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

type discardLedger struct{}

func (discardLedger) Replay(
	context.Context,
	keyed.Key,
	[]byte,
) (
	[]byte,
	bool,
	error,
) {
	return nil, false, nil
}

func (discardLedger) Remember(
	context.Context,
	keyed.Key,
	[]byte,
	[]byte,
) error {
	return nil
}

func newContract() contract.Contract {
	return contract.New(fixedClock{now: epoch()}, discardLedger{}, idleLease{}, fixedTrace{})
}

func newExports(
	instance *fakeInstance,
) exporter.Exports {
	return newContract().Exports(instance, "git", "Demo")
}

func userContext(
	t *testing.T,
) model.Context {
	t.Helper()
	return newContract().Action(sampleCall(), event.UserOrigin())
}

func wiredArg(
	t *testing.T,
	call recordedCall,
	index int,
) wittypes.Context {
	t.Helper()
	wired, isContext := call.args[index].(wittypes.Context)
	require.True(t, isContext)
	return wired
}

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
			instance := &fakeInstance{results: tt.results}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, fault.ErrFailed)
		})
	}
}

func TestExportsPassTheRuntimeErrorThrough(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "a crash", err: budget.ErrCPUBudget},
		{name: "a wall clock stop", err: budget.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{err: tt.err}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestAction(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[wittypes.ActionResult, wittypes.Error]
		want   wittypes.ActionResult
		is     error
	}{
		{
			name:   "value",
			result: witabi.Result[wittypes.ActionResult, wittypes.Error]{Ok: wittypes.ActionResult{Value: "done"}},
			want:   wittypes.ActionResult{Value: "done"},
		},
		{
			name:   "error",
			result: witabi.Result[wittypes.ActionResult, wittypes.Error]{Err: wittypes.ErrorFull{}, Failed: true},
			is:     ceiling.ErrFull,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built := userContext(t)

			got, err := newExports(instance).Action(context.Background(), "git.merge", built, `{"a":1}`)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.calls[0]
			require.Equal(t, "action", call.export)
			require.Equal(t, "git.merge", call.args[0])
			require.Equal(t, wittypes.OriginUser{}, wiredArg(t, call, 1).Origin)
			require.Equal(t, `{"a":1}`, call.args[2])
		})
	}
}

func failedServe(
	wired wittypes.Error,
) []any {
	return []any{witabi.Result[string, wittypes.Error]{Err: wired, Failed: true}}
}

func requireOwnWords(
	t *testing.T,
	err error,
	reason string,
) {
	t.Helper()
	if reason == "" {
		return
	}
	wrapped := fmt.Errorf("extui: action %s of %s: %w", "git.discard", "git", err)
	require.Equal(t, reason, problem.Of(wrapped).Message, "the extension's own words")
	require.Contains(t, wrapped.Error(), "extui: action git.discard of git: ", "the log keeps the path")
}

func TestExportsMapGuestErrors(t *testing.T) {
	tests := []struct {
		name   string
		wired  wittypes.Error
		is     error
		reason string
	}{
		{name: "refused", wired: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "work-at-risk 2 files"}}, is: verdict.ErrRefused, reason: "work-at-risk 2 files"},
		{name: "needs approval", wired: wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}}, is: verdict.ErrNeedsApproval},
		{name: "unavailable", wired: wittypes.ErrorUnavailable{Value: "busy"}, is: fault.ErrUnavailable, reason: "busy"},
		{name: "invalid", wired: wittypes.ErrorInvalid{Value: "bad"}, is: fault.ErrInvalid, reason: "bad"},
		{name: "not found", wired: wittypes.ErrorNotFound{Value: "thread"}, is: fault.ErrNotFound, reason: "thread"},
		{name: "conflict", wired: wittypes.ErrorConflict{Value: 7}, is: storageop.ErrConflict},
		{name: "timeout", wired: wittypes.ErrorTimeout{}, is: fault.ErrTimeout},
		{name: "cancelled", wired: wittypes.ErrorCancelled{}, is: fault.ErrCancelled},
		{name: "failed", wired: wittypes.ErrorFailed{Value: "boom"}, is: fault.ErrFailed, reason: "boom"},
		{name: "full", wired: wittypes.ErrorFull{}, is: ceiling.ErrFull},
		{name: "unknown", wired: nil, is: fault.ErrFailed},
		{name: "unknown denial", wired: wittypes.ErrorDenied{}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: failedServe(tt.wired)}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, tt.is)
			requireOwnWords(t, err, tt.reason)
		})
	}
}

func TestExportsKeepTheDenialDetail(t *testing.T) {
	tests := []struct {
		name   string
		wired  wittypes.Error
		denial verdict.Denial
	}{
		{
			name:   "refused reason",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "loop"}},
			denial: verdict.Refuse("loop"),
		},
		{
			name:   "needed grant",
			wired:  wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "process:git"}},
			denial: verdict.RequireApproval("git", "process:git"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: failedServe(tt.wired)}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, verdict.ErrDenied)
			var denied verdict.Denied
			require.ErrorAs(t, err, &denied)
			require.Equal(t, tt.denial, denied.Denial)
		})
	}
}

func TestOnEvent(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[witabi.Unit, wittypes.Error]
		is     error
	}{
		{name: "acknowledged", result: witabi.Result[witabi.Unit, wittypes.Error]{}},
		{
			name:   "denied counts as an error to the caller",
			result: witabi.Result[witabi.Unit, wittypes.Error]{Err: wittypes.ErrorTimeout{}, Failed: true},
			is:     fault.ErrTimeout,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built, err := newContract().Event(sampleCall(), "fs.changed")
			require.NoError(t, err)

			err = newExports(instance).OnEvent(context.Background(), "evt-1", "fs.changed", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.calls, 1)
			call := instance.calls[0]
			require.Equal(t, "on-event", call.export)
			require.Equal(t, []any{"evt-1", "fs.changed", "{}"}, call.args[:3])
			require.Equal(t, wittypes.OriginEvent{Value: "fs.changed"}, wiredArg(t, call, 3).Origin)
			require.Equal(t, event.OriginKindEvent, call.bound.Origin.Kind())
		})
	}
}

func TestActivate(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[witabi.Unit, string]
		is     error
	}{
		{name: "ok", result: witabi.Result[witabi.Unit, string]{}},
		{name: "guest says no", result: witabi.Result[witabi.Unit, string]{Err: "no repo", Failed: true}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built := userContext(t)

			err := newExports(instance).Activate(context.Background(), built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.calls, 1)
			call := instance.calls[0]
			require.Equal(t, "activate", call.export)
			require.Equal(t, built, call.bound)
			require.True(t, call.hasLimit)
			require.Equal(t, built.Deadline, call.deadline)
			require.Equal(t, uint64(built.Deadline.UnixMilli()), wiredArg(t, call, 0).DeadlineMs)
		})
	}
}

func TestActivateRefusesAContextWithoutOrigin(t *testing.T) {
	instance := &fakeInstance{}

	err := newExports(instance).Activate(context.Background(), model.Context{})

	require.ErrorIs(t, err, fault.ErrInvalid)
	require.Empty(t, instance.calls)
}

func TestActivatePassesTheRuntimeFailure(t *testing.T) {
	instance := &fakeInstance{err: crash.ErrArgument}

	err := newExports(instance).Activate(context.Background(), userContext(t))

	require.ErrorIs(t, err, crash.ErrArgument)
}

func TestDeactivate(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "ok"},
		{name: "runtime failure", err: budget.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{err: tt.err}

			err := newExports(instance).Deactivate(context.Background())

			require.ErrorIs(t, err, tt.err)
			require.Len(t, instance.calls, 1)
			require.Equal(t, "deactivate", instance.calls[0].export)
			require.Empty(t, instance.calls[0].args)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), instance.calls[0].deadline)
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
			served := userContext(t)
			served.Caller = "other"
			served.IdempotencyKey = idempotency.Key(tt.key)
			instance := &fakeInstance{results: []any{witabi.Result[string, wittypes.Error]{Ok: `{"ok":true}`}}}

			got, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", served)

			require.NoError(t, err)
			require.Equal(t, `{"ok":true}`, got)
			call := instance.calls[0]
			require.Equal(t, "serve", call.export)
			wired := wiredArg(t, call, 3)
			require.Equal(t, wittypes.OriginUser{}, wired.Origin)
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
		built, err := newContract().Slot(sampleCall())
		require.NoError(t, err)
		builts = append(builts, built)
	}
	return builts
}

func TestSlot(t *testing.T) {
	footer := wittypes.SlotItemFooter{Value: wittypes.Footer{}}
	lists := [][]wittypes.SlotItem{{footer}, {}}
	tests := []struct {
		name    string
		results []any
		count   int
		want    [][]wittypes.SlotItem
		is      error
	}{
		{name: "one list per context", results: []any{lists}, count: 2, want: lists},
		{name: "wrong shape", results: []any{"x"}, count: 1, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: tt.results}
			builts := slotContexts(t, tt.count)

			got, err := newExports(instance).Slot(context.Background(), "new-thread.footer", builts)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.calls[0]
			require.Equal(t, "slot", call.export)
			require.Equal(t, "new-thread.footer", call.args[0])
			require.Len(t, call.args[1], tt.count)
			require.Equal(t, builts[0].Deadline, call.deadline)
		})
	}
}

func TestSlotNeedsAContext(t *testing.T) {
	instance := &fakeInstance{}

	_, err := newExports(instance).Slot(context.Background(), "new-thread.footer", nil)

	require.ErrorIs(t, err, fault.ErrInvalid)
	require.Empty(t, instance.calls)
}

func TestMcpCall(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[wittypes.ToolOutcome, wittypes.Error]
		want   wittypes.ToolOutcome
		is     error
	}{
		{
			name:   "pending",
			result: witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Ok: wittypes.ToolOutcomePending{Value: "wait-1"}},
			want:   wittypes.ToolOutcomePending{Value: "wait-1"},
		},
		{
			name:   "error",
			result: witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Err: wittypes.ErrorCancelled{}, Failed: true},
			is:     fault.ErrCancelled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built, err := newContract().Event(sampleCall(), "tool")
			require.NoError(t, err)

			got, err := newExports(instance).McpCall(context.Background(), "get_review_scope", "{}", built)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, got)
			call := instance.calls[0]
			require.Equal(t, "mcp-call", call.export)
			require.Equal(t, []any{"get_review_scope", "{}"}, call.args[:2])
		})
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func sampleCall() scope.ContextCall {
	return scope.ContextCall{
		ContextScope: scope.ContextScope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}

type fixedTrace struct{}

func (fixedTrace) New() string { return "trace" }

type idleLease struct{}

func (idleLease) Progress(
	context.Context,
	string,
	*uint8,
	string,
) error {
	return nil
}

func (idleLease) SaveState(
	context.Context,
	string,
	json.RawMessage,
) error {
	return nil
}

func (idleLease) Lapse(
	context.Context,
	string,
	problem.Problem,
) error {
	return nil
}

func (idleLease) Hold(
	string,
) func() {
	return func() {}
}

type heldSource struct {
	events *[]string
}

func (s heldSource) Hold(
	id string,
) (
	release func(),
) {
	*s.events = append(*s.events, "hold "+id)
	return func() { *s.events = append(*s.events, "release "+id) }
}

func (s heldSource) CallState(
	built model.Context,
) callstate.State {
	return callstate.New(s, nil, built.Operation)
}

func (s heldSource) PrepareState(
	built model.Context,
) callstate.State {
	return callstate.NewPrepare(s, nil, built.Operation)
}

func TestAnExportHoldsItsOperationWhileItRuns(t *testing.T) {
	var events []string
	instance := &fakeInstance{results: []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{}}}
	instance.inspect = func(context.Context) { events = append(events, "call") }
	exports := exporter.New(instance, fixedClock{now: epoch()}, heldSource{events: &events}, idleLease{}, "git", "Demo")
	built := userContext(t)
	built.Operation = "op-1"

	_, err := exports.Action(context.Background(), "a", built, "{}")

	require.NoError(t, err)
	require.Equal(t, []string{"hold op-1", "call", "release op-1"}, events)
}

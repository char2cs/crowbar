package instance

import (
	"bytes"
	"context"
	"testing"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"

	witguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/guest"
)

type recordingGuest struct {
	witguest.Exports
	called string
}

func (guest *recordingGuest) Activate(
	context.Context,
	wittypes.Context,
) (
	result witabi.Result[witabi.Unit, string],
	err error,
) {
	guest.called = exportActivate
	return result, nil
}

func (guest *recordingGuest) Deactivate(context.Context) (err error) {
	guest.called = exportDeactivate
	return nil
}

func (guest *recordingGuest) Migrate(
	context.Context,
	uint32,
) (
	result witabi.Result[witabi.Unit, string],
	err error,
) {
	guest.called = exportMigrate
	return result, nil
}

func (guest *recordingGuest) OnEvent(
	context.Context,
	string,
	string,
	string,
	wittypes.Context,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	guest.called = exportOnEvent
	return result, nil
}

func (guest *recordingGuest) Slot(
	context.Context,
	string,
	[]wittypes.Context,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	guest.called = exportSlot
	return items, nil
}

func (guest *recordingGuest) Action(
	context.Context,
	string,
	wittypes.Context,
	string,
) (
	result witabi.Result[wittypes.ActionResult, wittypes.Error],
	err error,
) {
	guest.called = exportAction
	return result, nil
}

func (guest *recordingGuest) McpCall(
	context.Context,
	string,
	string,
	wittypes.Context,
) (
	result witabi.Result[wittypes.ToolOutcome, wittypes.Error],
	err error,
) {
	guest.called = exportMcpCall
	return result, nil
}

func (guest *recordingGuest) Serve(
	context.Context,
	string,
	string,
	string,
	wittypes.Context,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	guest.called = exportServe
	return result, nil
}

func TestGuestCallForDispatchesEveryExport(t *testing.T) {
	value := wittypes.Context{}
	tests := []struct {
		export  string
		args    []any
		badArgs []any
	}{
		{export: exportActivate, args: []any{value}, badArgs: []any{"x"}},
		{export: exportDeactivate, args: nil, badArgs: []any{1}},
		{export: exportMigrate, args: []any{uint32(1)}, badArgs: nil},
		{export: exportOnEvent, args: []any{"a", "b", "c", value}, badArgs: []any{"a"}},
		{export: exportSlot, args: []any{"s", []wittypes.Context{value}}, badArgs: []any{"s", value}},
		{export: exportAction, args: []any{"a", value, "v"}, badArgs: []any{value, "a", "v"}},
		{export: exportMcpCall, args: []any{"n", "a", value}, badArgs: []any{"n"}},
		{export: exportServe, args: []any{"i", "f", "a", value}, badArgs: []any{"i", "f", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.export, func(t *testing.T) {
			call, found := guestCallFor(tt.export)
			require.True(t, found)
			guest := &recordingGuest{}
			_, err := call(context.Background(), guest, tt.args)
			require.NoError(t, err)
			require.Equal(t, tt.export, guest.called)
			_, err = call(context.Background(), &recordingGuest{}, tt.badArgs)
			require.ErrorIs(t, err, crash.ErrArgument)
		})
	}
}

func TestGuestCallForUnknownExport(t *testing.T) {
	call, found := guestCallFor("teleport")
	require.False(t, found)
	require.Nil(t, call)
}

func TestInstanceCallActionReturnsTypedResults(t *testing.T) {
	denial := wittypes.DenialNeedsApproval{Value: "fs:read-write"}
	tests := []actionCase{
		{name: "echo", id: "plain", wantValue: "plain"},
		{name: "host result flows back", id: "allocate", values: "repo", wantValue: "/allocated/repo"},
		{name: "denial variant flows back", id: "denied", wantDenial: denial},
	}
	for _, fixture := range fixtureNames() {
		runActionCases(t, fixture, tests)
	}
}

func runActionCases(
	t *testing.T,
	fixture string,
	tests []actionCase,
) {
	t.Helper()
	for _, tt := range tests {
		t.Run(fixture+"/"+tt.name, func(t *testing.T) { verifyAction(t, fixture, tt) })
	}
}

func TestInstanceCallEveryExport(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	value := testContext()
	toolDone := wittypes.ToolOutcomeDone{Value: wittypes.ToolResult{Text: "tool", Images: []witabi.Tuple2[string, []uint8]{}}}
	tests := []struct {
		name string
		args []any
		want []any
	}{
		{name: "activate", args: []any{value}, want: []any{witabi.Result[witabi.Unit, string]{}}},
		{name: "deactivate", want: []any{}},
		{name: "migrate", args: []any{uint32(1)}, want: []any{witabi.Result[witabi.Unit, string]{}}},
		{
			name: "on-event",
			args: []any{"id", "name", "{}", value},
			want: []any{witabi.Result[witabi.Unit, wittypes.Error]{}},
		},
		{
			name: "slot",
			args: []any{"files", []wittypes.Context{value, value}},
			want: []any{[][]wittypes.SlotItem{{}, {}}},
		},
		{
			name: "mcp-call",
			args: []any{"tool", "{}", value},
			want: []any{witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Ok: toolDone}},
		},
		{
			name: "serve",
			args: []any{"iface", "fn", "{}", value},
			want: []any{witabi.Result[string, wittypes.Error]{Ok: "null"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := instance.Call(ctx, tt.name, tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestInstanceCallRejectsBadCalls(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	tests := []struct {
		name   string
		export string
		args   []any
		want   error
	}{
		{name: "unknown export", export: "teleport", want: ErrUnknownExport},
		{name: "missing argument", export: "migrate", want: crash.ErrArgument},
		{name: "wrong argument type", export: "migrate", args: []any{"one"}, want: crash.ErrArgument},
		{name: "extra argument", export: "deactivate", args: []any{1}, want: crash.ErrArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := instance.Call(ctx, tt.export, tt.args...)
			require.ErrorIs(t, err, tt.want)
			require.Nil(t, results)
			var crashed *crash.Error
			require.NotErrorAs(t, err, &crashed)
		})
	}
}

func FuzzInstanceCallRoundTripsWitValues(f *testing.F) {
	ctx := context.Background()
	linker := newTestLoader(ctx, f)
	module := compileFixture(ctx, f, linker, rustFixture)
	instance := instantiateFixture(ctx, f, linker, module, wit.Imports{})
	f.Add("plain", "hint", uint8(0), uint64(0))
	f.Add("", "", uint8(1), uint64(1))
	f.Add("unicode é世\U0001f600", "\x00", uint8(2), uint64(1<<63))
	f.Add("long", string(bytes.Repeat([]byte("x"), 4096)), uint8(3), ^uint64(0))
	f.Fuzz(func(
		t *testing.T,
		id string,
		hint string,
		origin uint8,
		deadline uint64,
	) {
		verifyEcho(ctx, t, instance, id, hint, origin, deadline)
	})
}

func verifyEcho(
	ctx context.Context,
	t *testing.T,
	instance Instance,
	id string,
	hint string,
	origin uint8,
	deadline uint64,
) {
	t.Helper()
	if !utf8.ValidString(id) || !utf8.ValidString(hint) {
		return
	}
	value := testContext()
	value.TraceId = hint
	value.DeadlineMs = deadline
	value.Origin = fuzzOrigin(origin, hint)
	value.Params = []witabi.Tuple2[string, string]{{F0: id, F1: hint}}
	echoed := "echo:" + id
	results, err := instance.Call(ctx, "action", echoed, value, hint)
	require.NoError(t, err)
	outcome := actionOutcome(t, results)
	require.False(t, outcome.Failed)
	require.Equal(t, echoed, outcome.Ok.Value)
}

func fuzzOrigin(
	selector uint8,
	text string,
) (
	origin wittypes.Origin,
) {
	switch selector % 4 {
	case 0:
		return wittypes.OriginUser{}
	case 1:
		return wittypes.OriginAgent{Value: text}
	case 2:
		return wittypes.OriginEvent{Value: text}
	}
	return wittypes.OriginPage{Value: text}
}

package instance

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/guest"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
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

package instance

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type recordingGuest struct {
	wit.Guest
	called string
}

func (guest *recordingGuest) Activate(
	context.Context,
	wit.Context,
) (
	result wit.Result[wit.Unit, string],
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
	result wit.Result[wit.Unit, string],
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
	wit.Context,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	guest.called = exportOnEvent
	return result, nil
}

func (guest *recordingGuest) Slot(
	context.Context,
	string,
	[]wit.Context,
) (
	items [][]wit.SlotItem,
	err error,
) {
	guest.called = exportSlot
	return items, nil
}

func (guest *recordingGuest) Action(
	context.Context,
	string,
	wit.Context,
	string,
) (
	result wit.Result[wit.ActionResult, wit.Error],
	err error,
) {
	guest.called = exportAction
	return result, nil
}

func (guest *recordingGuest) McpCall(
	context.Context,
	string,
	string,
	wit.Context,
) (
	result wit.Result[wit.ToolOutcome, wit.Error],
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
	wit.Context,
) (
	result wit.Result[string, wit.Error],
	err error,
) {
	guest.called = exportServe
	return result, nil
}

func TestGuestCallForDispatchesEveryExport(t *testing.T) {
	value := wit.Context{}
	tests := []struct {
		export  string
		args    []any
		badArgs []any
	}{
		{export: exportActivate, args: []any{value}, badArgs: []any{"x"}},
		{export: exportDeactivate, args: nil, badArgs: []any{1}},
		{export: exportMigrate, args: []any{uint32(1)}, badArgs: nil},
		{export: exportOnEvent, args: []any{"a", "b", "c", value}, badArgs: []any{"a"}},
		{export: exportSlot, args: []any{"s", []wit.Context{value}}, badArgs: []any{"s", value}},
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

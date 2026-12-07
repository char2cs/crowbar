package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type recordingGuest struct {
	Guest
	called string
}

func (guest *recordingGuest) Activate(
	context.Context,
	Context,
) (
	result Result[Unit, string],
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
	result Result[Unit, string],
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
	Context,
) (
	result Result[Unit, Error],
	err error,
) {
	guest.called = exportOnEvent
	return result, nil
}

func (guest *recordingGuest) Slot(
	context.Context,
	string,
	[]Context,
) (
	items [][]SlotItem,
	err error,
) {
	guest.called = exportSlot
	return items, nil
}

func (guest *recordingGuest) Action(
	context.Context,
	string,
	Context,
	string,
) (
	result Result[ActionResult, Error],
	err error,
) {
	guest.called = exportAction
	return result, nil
}

func (guest *recordingGuest) McpCall(
	context.Context,
	string,
	string,
	Context,
) (
	result Result[ToolOutcome, Error],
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
	Context,
) (
	result Result[string, Error],
	err error,
) {
	guest.called = exportServe
	return result, nil
}

func TestGuestCallForDispatchesEveryExport(t *testing.T) {
	value := Context{}
	tests := []struct {
		export  string
		args    []any
		badArgs []any
	}{
		{export: exportActivate, args: []any{value}, badArgs: []any{"x"}},
		{export: exportDeactivate, args: nil, badArgs: []any{1}},
		{export: exportMigrate, args: []any{uint32(1)}, badArgs: nil},
		{export: exportOnEvent, args: []any{"a", "b", "c", value}, badArgs: []any{"a"}},
		{export: exportSlot, args: []any{"s", []Context{value}}, badArgs: []any{"s", value}},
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
			require.ErrorIs(t, err, ErrArgument)
		})
	}
}

func TestGuestCallForUnknownExport(t *testing.T) {
	call, found := guestCallFor("teleport")
	require.False(t, found)
	require.Nil(t, call)
}

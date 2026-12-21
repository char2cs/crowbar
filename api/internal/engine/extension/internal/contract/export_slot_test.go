package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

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

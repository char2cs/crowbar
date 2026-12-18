package eventhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost/eventtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestEventsEmit(t *testing.T) {
	tests := []struct {
		name    string
		open    func() context.Context
		event   string
		payload string
		want    runtime.Error
		emitted int
	}{
		{name: "a declared event with a valid payload is emitted", open: storagetest.CallContext, event: "git.review-changed", payload: `{"thread":"t1"}`, emitted: 1},
		{name: "an undeclared event is refused", open: storagetest.CallContext, event: "git.nope", payload: `{}`, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "event git.nope is not declared"}}},
		{name: "a payload that breaks the schema is invalid", open: storagetest.CallContext, event: "git.review-changed", payload: `{"thread":1}`, want: runtime.ErrorInvalid{}},
		{name: "a payload that is not JSON is invalid", open: storagetest.CallContext, event: "git.review-changed", payload: `{`, want: runtime.ErrorInvalid{}},
		{name: "outside a call it fails", open: context.Background, event: "git.review-changed", payload: `{"thread":"t1"}`, want: runtime.ErrorFailed{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emitted := &eventtest.RecordedFacts{}

			result, err := eventtest.NewEvents(emitted, &eventtest.SteppingClock{Current: scopetest.Epoch()}).Emit(tt.open(), tt.event, tt.payload)

			require.NoError(t, err)
			require.Len(t, emitted.Facts, tt.emitted)
			require.Equal(t, tt.emitted == 0, result.Failed)
			require.IsType(t, tt.want, result.Err)
		})
	}
}

func TestEventsEmitStampsTheFact(t *testing.T) {
	emitted := &eventtest.RecordedFacts{}

	_, err := eventtest.NewEvents(emitted, &eventtest.SteppingClock{Current: scopetest.Epoch()}).Emit(storagetest.CallContext(), "git.review-changed", `{"thread":"t1"}`)

	require.NoError(t, err)
	require.Equal(t, []event.Fact{{
		Name:    "git.review-changed",
		Space:   "space-1",
		Payload: json.RawMessage(`{"thread":"t1"}`),
		Trace:   "trace-1",
		Source:  "git",
	}}, emitted.Facts)
}

func TestEventsEmitSurfacesBusFailure(t *testing.T) {
	emitted := &eventtest.RecordedFacts{Failure: errors.New("bus down")}

	result, err := eventtest.NewEvents(emitted, &eventtest.SteppingClock{Current: scopetest.Epoch()}).Emit(storagetest.CallContext(), "git.review-changed", `{"thread":"t1"}`)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFailed{Value: "bus down"}, result.Err)
}

func TestEventsEmitRunsInsideTheHostTransaction(t *testing.T) {
	emitted := &eventtest.RecordedFacts{}

	result, err := eventtest.NewEvents(emitted, &eventtest.SteppingClock{Current: scopetest.Epoch()}).Emit(storagetest.CallContext(), "git.review-changed", `{"thread":"t"}`)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, []any{"host-tx"}, emitted.Txs)
}

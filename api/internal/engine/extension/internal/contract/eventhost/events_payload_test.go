package eventhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestEventsPayloadValidation(t *testing.T) {
	tests := []struct {
		name    string
		schema  string
		payload string
		want    wittypes.Error
	}{
		{name: "payload matching the schema", schema: reviewSchema, payload: `{"thread":"t"}`},
		{name: "missing required property", schema: reviewSchema, payload: `{}`, want: wittypes.ErrorInvalid{}},
		{name: "extra property under additionalProperties false", schema: reviewSchema, payload: `{"thread":"t","x":1}`, want: wittypes.ErrorInvalid{}},
		{name: "a schema that is not JSON is a host failure", schema: `{`, payload: `{}`, want: wittypes.ErrorFailed{}},
		{name: "a remote reference is refused", schema: `{"$ref":"https://example.com/s.json"}`, payload: `{}`, want: wittypes.ErrorFailed{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := eventhost.NewEvents(owner, fakeSchemas{"git.e": tt.schema}, &recordedFacts{}, hostAtomic{}, &steppingClock{now: epoch()})

			result, err := events.Emit(callContext(), "git.e", tt.payload)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.IsType(t, tt.want, result.Err)
		})
	}
}

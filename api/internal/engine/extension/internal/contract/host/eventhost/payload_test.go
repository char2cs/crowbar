package eventhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestEventsPayloadValidation(t *testing.T) {
	tests := []struct {
		name    string
		schema  string
		payload string
		want    runtime.Error
	}{
		{name: "payload matching the schema", schema: ReviewSchema, payload: `{"thread":"t"}`},
		{name: "missing required property", schema: ReviewSchema, payload: `{}`, want: runtime.ErrorInvalid{}},
		{name: "extra property under additionalProperties false", schema: ReviewSchema, payload: `{"thread":"t","x":1}`, want: runtime.ErrorInvalid{}},
		{name: "a schema that is not JSON is a host failure", schema: `{`, payload: `{}`, want: runtime.ErrorFailed{}},
		{name: "a remote reference is refused", schema: `{"$ref":"https://example.com/s.json"}`, payload: `{}`, want: runtime.ErrorFailed{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := eventhost.New(Owner, fakeSchemas{"git.e": tt.schema}, &recordedFacts{}, NewHostAtomic(), &steppingClock{Current: Epoch()})

			result, err := events.Emit(CallContext(), "git.e", tt.payload)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.IsType(t, tt.want, result.Err)
		})
	}
}

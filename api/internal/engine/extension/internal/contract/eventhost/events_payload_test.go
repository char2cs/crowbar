package eventhost_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
			events := eventhost.New(owner, fakeSchemas{"git.e": tt.schema}, &recordedFacts{}, hostAtomic{}, &recordedErrands{}, &steppingClock{now: epoch()})

			result, err := events.Emit(callContext(), "git.e", tt.payload)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.IsType(t, tt.want, result.Err)
		})
	}
}

const owner extension.ID = "git"

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func callContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

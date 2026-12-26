package response_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

func TestWriteOperation(t *testing.T) {
	tests := []struct {
		name string
		op   operation.Operation
	}{
		{name: "minimal", op: operation.Operation{ID: "o1", Version: 1}},
		{name: "with consent and attempt", op: operation.Operation{ID: "o2", Consent: consent.DiscardWorkAtRisk, Attempt: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, rec := newContext(t)

			response.WriteOperation(ctx, tt.op)

			assert.Equal(t, http.StatusAccepted, rec.Code)
			want, err := json.Marshal(map[string]any{
				"success": true,
				"data":    map[string]any{"operation": tt.op},
			})
			require.NoError(t, err)
			assert.JSONEq(t, string(want), rec.Body.String())
		})
	}
}

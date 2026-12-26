package operation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestState(t *testing.T) {
	tests := []struct {
		state         operation.State
		wantOpen      bool
		wantRetryable bool
	}{
		{operation.Accepted, true, false},
		{operation.Running, true, false},
		{operation.Succeeded, false, false},
		{operation.Failed, false, true},
		{operation.Lapsed, false, true},
		{operation.Cancelled, false, false},
	}
	for _, tc := range tests {
		t.Run(string(tc.state), func(t *testing.T) {
			assert.Equal(t, tc.wantOpen, tc.state.Open())
			assert.Equal(t, tc.wantRetryable, tc.state.Retryable())
		})
	}
}

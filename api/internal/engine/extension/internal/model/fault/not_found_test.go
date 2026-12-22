package fault_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestNotFound(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		message string
	}{
		{name: "carries its text", reason: "thread", message: "not found: thread"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := tt.reason
			var err error = fault.NotFound{What: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, fault.ErrNotFound)
			require.Equal(t, problem.NotFound, problem.CodeOf(err))

			var target fault.NotFound
			require.ErrorAs(t, err, &target)
		})
	}
}

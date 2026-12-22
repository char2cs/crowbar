package fault_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestInvalid(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		message string
	}{
		{name: "carries its text", reason: "bad key", message: "invalid: bad key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := tt.reason
			var err error = fault.Invalid{Reason: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Equal(t, problem.InvalidArgument, problem.CodeOf(err))

			var target fault.Invalid
			require.ErrorAs(t, err, &target)
		})
	}
}

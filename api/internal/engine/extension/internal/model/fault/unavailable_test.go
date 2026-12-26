package fault_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestUnavailable(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		message string
	}{
		{name: "carries its text", reason: "busy", message: "unavailable: busy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := tt.reason
			var err error = fault.Unavailable{Reason: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, fault.ErrUnavailable)
			require.Equal(t, problem.Unavailable, problem.CodeOf(err))

			var target fault.Unavailable
			require.ErrorAs(t, err, &target)
		})
	}
}

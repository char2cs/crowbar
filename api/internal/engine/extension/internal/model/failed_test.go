package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestFailed(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		message string
	}{
		{name: "carries its text", reason: "disk", message: "failed: disk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := tt.reason
			var err error = model.Failed{Reason: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, model.ErrFailed)
			require.Equal(t, problem.Internal, problem.CodeOf(err))

			var target model.Failed
			require.ErrorAs(t, err, &target)
		})
	}
}

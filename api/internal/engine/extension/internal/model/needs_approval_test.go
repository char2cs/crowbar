package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestNeedsApproval(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		message string
	}{
		{name: "carries its text", reason: "process:git", message: "needs approval: process:git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := tt.reason
			var err error = model.NeedsApproval{Grant: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, model.ErrNeedsApproval)
			require.Equal(t, problem.Forbidden, problem.CodeOf(err))

			var target model.NeedsApproval
			require.ErrorAs(t, err, &target)
		})
	}
}

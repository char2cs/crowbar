package verdict_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
			var err error = verdict.RequireApproval("git", reason)

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, verdict.ErrNeedsApproval)
			require.Equal(t, problem.NeedsApproval, problem.CodeOf(err))
			require.Equal(t, "git", problem.Of(err).Extension)
			require.Equal(t, reason, problem.Of(err).Message)

			var target verdict.Denial
			require.ErrorAs(t, err, &target)
			require.Equal(t, reason, target.Detail())
		})
	}
}

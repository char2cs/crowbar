package verdict_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestDenied(t *testing.T) {
	tests := []struct {
		name    string
		denial  verdict.Denial
		message string
		is      error
		code    problem.Code
	}{
		{name: "by policy", denial: verdict.Refuse("loop"), message: "refused: loop", is: verdict.ErrRefused, code: problem.Forbidden},
		{name: "pending approval", denial: verdict.RequireApproval("git", "net:host"), message: "needs approval: net:host", is: verdict.ErrNeedsApproval, code: problem.NeedsApproval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error = verdict.Denied{Denial: tt.denial}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, verdict.ErrDenied)
			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.code, problem.CodeOf(err))

			var target verdict.Denied
			require.ErrorAs(t, err, &target)
			require.Equal(t, tt.denial, target.Denial)
		})
	}
}

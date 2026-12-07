package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
			var err error = model.Invalid{Reason: reason}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, model.ErrInvalid)
			require.Equal(t, problem.InvalidArgument, problem.CodeOf(err))

			var target model.Invalid
			require.ErrorAs(t, err, &target)
		})
	}
}

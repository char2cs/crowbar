package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestConflict(t *testing.T) {
	tests := []struct {
		name     string
		revision uint64
		message  string
	}{
		{name: "names the current revision", revision: 7, message: "conflict: current revision 7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error = model.Conflict{Revision: tt.revision}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, model.ErrConflict)
			require.Equal(t, problem.Conflict, problem.CodeOf(err))

			var target model.Conflict
			require.ErrorAs(t, err, &target)
			require.Equal(t, tt.revision, target.Revision)
		})
	}
}

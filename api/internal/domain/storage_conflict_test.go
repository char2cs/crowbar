package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestStorageConflict(t *testing.T) {
	tests := []struct {
		name     string
		revision uint64
		message  string
	}{
		{name: "names the current revision", revision: 7, message: "conflict: current revision 7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error = domain.StorageConflict{Revision: tt.revision}

			require.EqualError(t, err, tt.message)
			require.ErrorIs(t, err, domain.ErrStorageConflict)
			require.Equal(t, problem.Conflict, problem.CodeOf(err))

			var target domain.StorageConflict
			require.ErrorAs(t, err, &target)
			require.Equal(t, tt.revision, target.Revision)
		})
	}
}

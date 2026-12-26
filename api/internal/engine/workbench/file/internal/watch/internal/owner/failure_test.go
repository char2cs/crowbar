package owner_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
)

func TestStartFailureCodesOnlyTheWatchLimit(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		code  problem.Code
	}{
		{name: "no watches left", cause: fmt.Errorf("walk: %w", owner.ErrWatchLimit), code: problem.WatchLimit},
		{name: "anything else", cause: errors.New("boom"), code: problem.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := owner.StartFailure("watch: start", tt.cause)

			require.ErrorIs(t, err, tt.cause)
			require.Equal(t, tt.code, problem.CodeOf(err))
		})
	}
}

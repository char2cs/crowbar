package chunk_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/attachment/chunk"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFailureCarriesInvalidArgument(t *testing.T) {
	tests := []struct {
		err     error
		message string
	}{
		{chunk.ErrBeginBodyInvalid, "id and fileName required"},
		{chunk.ErrCompleteBodyInvalid, "fileName required"},
		{chunk.ErrOffsetRequired, "offset required"},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			require.EqualError(t, tt.err, tt.message)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(tt.err))
		})
	}
}

package owner

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/failure"
)

func TestOwner_SubmitRunsCommandsInOrderOnTheLoop(t *testing.T) {
	var order []int
	o := New(t.Context(), "test", &order, noShutdown[*[]int])
	t.Cleanup(o.Close)

	for i := range 3 {
		require.NoError(t, o.Submit(appendTo(i)))
	}

	assert.Equal(t, []int{0, 1, 2}, order)
}

func TestOwner_CloseRunsShutdownOnceAndRefusesSubmit(t *testing.T) {
	shutdowns := 0
	o := New(t.Context(), "test", 0, func(
		int,
	) {
		shutdowns++
	})

	o.Close()
	o.Close()

	assert.Equal(t, 1, shutdowns)
	assert.ErrorIs(t, o.Submit(noCommand), failure.ErrClosed)
}

func noShutdown[S any](
	S,
) {
}

func noCommand(
	context.Context,
	int,
) {
}

func appendTo(
	i int,
) func(context.Context, *[]int) {
	return func(
		_ context.Context,
		s *[]int,
	) {
		*s = append(*s, i)
	}
}

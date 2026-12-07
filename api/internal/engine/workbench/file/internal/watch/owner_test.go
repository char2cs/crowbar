package watch

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwner_SubmitRunsCommandsInOrderOnTheLoop(t *testing.T) {
	var order []int
	o := newOwner(t.Context(), "test", &order, noShutdown[*[]int])
	t.Cleanup(o.close)

	for i := range 3 {
		require.NoError(t, o.submit(appendTo(i)))
	}

	assert.Equal(t, []int{0, 1, 2}, order)
}

func TestOwner_CloseRunsShutdownOnceAndRefusesSubmit(t *testing.T) {
	shutdowns := 0
	o := newOwner(t.Context(), "test", 0, func(
		int,
	) {
		shutdowns++
	})

	o.close()
	o.close()

	assert.Equal(t, 1, shutdowns)
	assert.ErrorIs(t, o.submit(noCommand), ErrClosed)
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

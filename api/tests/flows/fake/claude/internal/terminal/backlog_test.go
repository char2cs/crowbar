package terminal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBacklogAwaitsALineThatHoldsTheWords(t *testing.T) {
	typed := newBacklog()
	typed.push("first")
	done := make(chan error, 1)
	go func() { done <- typed.await(t.Context(), holds("bye")) }()

	typed.push("then say bye")

	require.NoError(t, <-done)
	require.True(t, typed.waiting(), "the words are still to be read")
	require.NoError(t, typed.await(t.Context(), holds("first")), "a line that already waits counts")
}

func TestBacklogStopsWaitingWithItsContext(t *testing.T) {
	typed := newBacklog()
	typed.end()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- typed.await(ctx, holds("never")) }()

	cancel()

	require.ErrorIs(t, <-done, context.Canceled)
	_, open := typed.next(t.Context())
	require.False(t, open, "nothing comes after the end")
}

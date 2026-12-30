package program_test

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

type full struct {
	err error
}

func (f full) Write(
	[]byte,
) (
	written int,
	err error,
) {
	return 0, f.err
}

func TestPipes_AWriterThatRefusesEndsTheProgram(t *testing.T) {
	refused := errors.New("no room")
	f := ready(t)
	hold := fifo(t, "hold")

	got := <-f.start(t.Context(), f.script(`while echo more; do :; done; read line < "$1"`, hold), printing(full{err: refused}, io.Discard))

	require.ErrorIs(t, got.err, refused)
}

func TestPipes_InputNobodyReadsIsNoFailure(t *testing.T) {
	f := ready(t)
	streams := quiet()
	streams.Input = make([]byte, 1<<20)

	got := <-f.start(t.Context(), f.script("true"), streams)

	require.NoError(t, got.err)
}

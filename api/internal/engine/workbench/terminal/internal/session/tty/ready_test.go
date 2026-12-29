package tty

import (
	"io"
	"testing"

	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReady(t *testing.T) {
	ptmx, terminal, err := pty.Open()
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, terminal.Close())
		assert.NoError(t, ptmx.Close())
	})
	assert.False(t, Ready(ptmx), "nothing written")

	_, err = io.WriteString(terminal, "two")

	require.NoError(t, err)
	assert.True(t, Ready(ptmx), "written and not read")
	_, err = io.ReadFull(ptmx, make([]byte, 2))
	require.NoError(t, err)
	assert.True(t, Ready(ptmx), "one byte left")
	_, err = io.ReadFull(ptmx, make([]byte, 1))
	require.NoError(t, err)
	assert.False(t, Ready(ptmx), "all read")
	assert.False(t, Ready(closedFile(t)), "a closed file")
}

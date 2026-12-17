package transport

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSocketListener_Close_RemovesFile(t *testing.T) {
	sockPath := tempSocketPath(t)

	l, err := NewSocket("unix://" + sockPath)
	require.NoError(t, err)
	require.NoError(t, l.Close())

	_, err = os.Stat(sockPath)
	assert.True(t, os.IsNotExist(err), "socket file should be removed after Close")
}

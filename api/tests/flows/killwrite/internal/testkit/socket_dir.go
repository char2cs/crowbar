package testkit

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func SocketDir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kw")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

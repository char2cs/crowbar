//go:build darwin && cgo

package backend_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func TestNew_WatchesATree(t *testing.T) {
	be, err := backend.New(t.Context(), stream.Spec{Tree: t.TempDir(), Skip: func(string) bool { return false }})

	require.NoError(t, err)
	assert.NoError(t, be.Close())
}

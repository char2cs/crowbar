package program_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpawner_RefusesWhatCannotBeStarted(t *testing.T) {
	f := ready(t)
	command := f.script("true")
	command.Path = filepath.Join(f.dir, "missing")
	streams := quiet()
	started := false
	streams.Started = func() { started = true }

	got := <-f.start(t.Context(), command, streams)

	require.ErrorIs(t, got.err, os.ErrNotExist)
	assert.False(t, started)
}

package agent_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestSpawnStages_AttachmentsLiveUnderThePathsPortDirectory(t *testing.T) {
	w := newWorld(t)

	stored, err := agent.StagesOf(w.agent).Attachments.Upload("t1", "u1", "note.txt", []byte("hello"))

	require.NoError(t, err)
	data, _, err := agent.StagesOf(w.agent).Attachments.Get("t1", stored.FileName)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	assert.DirExists(t, filepath.Join(w.home, "attachments", "t1"))
}

func TestSpawnStages_ProbeExecutorResolvesThroughTheBinPathPort(t *testing.T) {
	w := newWorld(t)

	assert.Equal(t, os.Args[0], agent.StagesOf(w.agent).Probes.Executable("claude"))
}

func TestSpawnStages_LauncherRefusesAnEmptyCommand(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Launcher.Launch(t.Context(), nil, nil, "")

	require.ErrorIs(t, err, spawn.ErrEmptyCommand)
}

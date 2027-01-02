package deliver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type threadDirs struct{ env.Paths }

func (threadDirs) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, threadID)
}

func TestPromptFilesKeep_NamesTheStoredFileByItsPath(t *testing.T) {
	home := t.TempDir()
	stored := attachment.New(func(threadID string) string { return threadDirs{}.AttachmentsDir(home, threadID) })
	files := deliver.NewPromptFiles(stored, threadDirs{}, home)

	path, err := files.Keep("t1", "turns.md", []byte("hello"))
	_, refused := files.Keep("../t1", "turns.md", []byte("hello"))

	require.NoError(t, err)
	kept, err := os.ReadFile(filepath.FromSlash(path))
	require.NoError(t, err)
	assert.Equal(t, "hello", string(kept))
	require.ErrorIs(t, refused, problem.ErrInvalidArgument)
}

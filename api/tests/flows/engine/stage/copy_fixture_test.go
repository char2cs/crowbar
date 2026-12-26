package stage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"

	"github.com/stretchr/testify/require"
)

func TestCopyFixture(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(src, "sub"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(src, "script.yaml"), []byte("turn: []\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, "sub", "run.sh"), []byte("#!/bin/sh\n"), 0o700))
	dst := filepath.Join(t.TempDir(), "out")

	require.NoError(t, stage.CopyFixture(src, dst))

	body, err := os.ReadFile(filepath.Join(dst, "script.yaml"))
	require.NoError(t, err)
	require.Equal(t, "turn: []\n", string(body))
	info, err := os.Stat(filepath.Join(dst, "sub", "run.sh"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

func TestCopyFixtureRejects(t *testing.T) {
	linked := t.TempDir()
	require.NoError(t, os.Symlink("/etc/hosts", filepath.Join(linked, "link")))
	tests := []struct {
		name    string
		src     string
		wantErr error
	}{
		{name: "symlink", src: linked, wantErr: stage.ErrUnsupportedEntry},
		{name: "missing", src: filepath.Join(t.TempDir(), "gone"), wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, stage.CopyFixture(tc.src, t.TempDir()), tc.wantErr)
		})
	}
}

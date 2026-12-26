package fake_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/fake"
)

func TestRecordedRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "one argument", args: []string{"build"}},
		{name: "a target directory", args: []string{"build", "--target-dir"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			recorded := &fake.RecordedRun{Output: fake.WriteRustOutput}
			args := append(tt.args, dir)
			require.NoError(t, recorded.Run(context.Background(), "", "cargo", args...))
			require.Equal(t, [][]string{append([]string{"cargo"}, args...)}, recorded.Calls)
			require.FileExists(t, filepath.Join(dir, "wasm32-wasip2", "release", "guest.wasm"))
		})
	}
}

func TestReadArchiveReadsAWrittenManifest(t *testing.T) {
	manifest := "id: sample\nversion: 1.0.0\n"
	source := fake.WriteManifest(t, t.TempDir(), manifest)
	path, err := build.Pack(source, t.TempDir(), t.TempDir())
	require.NoError(t, err)
	require.Contains(t, fake.ReadArchive(t, path)["crowbar.extension.yaml"], manifest)
}

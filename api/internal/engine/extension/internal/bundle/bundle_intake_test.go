package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestReceive(t *testing.T) {
	stage, home := newUnpacker(t, &fakeCompiler{})
	source := write(t, []byte("package bytes"))

	incoming, err := stage.Receive(source)

	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "incoming", filepath.Base(source)), incoming)
	got, err := os.ReadFile(incoming)
	require.NoError(t, err)
	require.Equal(t, []byte("package bytes"), got)
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestReceive_Refusals(t *testing.T) {
	tests := []struct {
		name   string
		source func(t *testing.T) string
		is     error
	}{
		{
			name: "over 32 MiB",
			source: func(t *testing.T) string {
				t.Helper()
				path := filepath.Join(t.TempDir(), "big")
				big, err := os.Create(path)
				require.NoError(t, err)
				require.NoError(t, big.Truncate(32<<20+1))
				require.NoError(t, big.Close())
				return path
			},
			is: bundle.ErrUnpackRejected,
		},
		{
			name: "missing file",
			source: func(t *testing.T) string {
				t.Helper()
				return filepath.Join(t.TempDir(), "absent")
			},
			is: os.ErrNotExist,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage, home := newUnpacker(t, &fakeCompiler{})

			_, err := stage.Receive(tt.source(t))

			require.ErrorIs(t, err, tt.is)
			require.NoDirExists(t, filepath.Join(home, "incoming"))
		})
	}
}

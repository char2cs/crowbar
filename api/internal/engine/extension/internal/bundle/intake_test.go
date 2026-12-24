package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestUnpacker_Wasm(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "2.0.0")

	got, err := stage.Wasm("demo")
	require.NoError(t, err)
	require.Equal(t, "wasm-2.0.0", string(got))

	_, err = stage.Wasm("absent")
	require.ErrorIs(t, err, fault.ErrNotFound)
}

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
			is: archive.ErrRejected,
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

type unwritableCase struct {
	name   string
	locked string
	write  func(
		t *testing.T,
		stage bundle.Unpacker,
	) error
}

func (c unwritableCase) check(
	t *testing.T,
) {
	stage, home := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	install(t, stage, "2.0.0")
	locked := filepath.Join(home, c.locked)
	require.NoError(t, os.Chmod(locked, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(locked, 0o700)) })

	err := c.write(t, stage)

	require.ErrorIs(t, err, archive.ErrUnwritten)
	require.ErrorIs(t, err, os.ErrPermission)
}

func receiveAPackage(
	t *testing.T,
	stage bundle.Unpacker,
) error {
	t.Helper()
	_, err := stage.Receive(write(t, []byte("package bytes")))
	return err
}

func activateAVersion(
	_ *testing.T,
	stage bundle.Unpacker,
) error {
	return stage.Rotation.Activate("demo", "1.0.0")
}

func TestUnwritableHomeIsReportedAsAWriteFailure(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	tests := []unwritableCase{
		{name: "receive a package", locked: ".", write: receiveAPackage},
		{name: "activate a version", locked: "demo", write: activateAVersion},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

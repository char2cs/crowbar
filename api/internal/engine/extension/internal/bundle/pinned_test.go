package bundle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestPinned(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)
	tests := []struct {
		name    string
		version string
		file    string
		want    string
		is      error
	}{
		{"reads a file of the pinned staged version", "2.0.0", wasmFile, "wasm-2.0.0", nil},
		{"reads a file of the current version", "1.0.0", wasmFile, "wasm-1.0.0", nil},
		{"refuses a path that climbs out", "2.0.0", "../x", "", fault.ErrInvalid},
		{"reports a missing file", "2.0.0", "absent", "", fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.Pinned(tt.version).File("demo", tt.file)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestPinned_ManifestIsTheVersionsManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	got, err := stage.Pinned("2.0.0").Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), "2.0.0")
}

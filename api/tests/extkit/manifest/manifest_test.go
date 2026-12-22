package manifest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

func TestReadManifest(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    manifest.Manifest
		wantErr error
	}{
		{
			name: "wasm defaults",
			body: "id: sample\nversion: 1.2.0\nworld: crowbar:extension/extension@1.0.0\n",
			want: manifest.Manifest{ID: "sample", Version: "1.2.0", World: "crowbar:extension/extension@1.0.0", Wasm: "extension.wasm"},
		},
		{
			name: "wasm named",
			body: "id: sample\nversion: 1.2.0\nwasm: guest.wasm\n",
			want: manifest.Manifest{ID: "sample", Version: "1.2.0", Wasm: "guest.wasm"},
		},
		{name: "no identity", body: "world: w\n", wantErr: manifest.ErrIdentity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := manifest.ReadManifest(fixture.WriteManifest(t, t.TempDir(), tt.body))
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestReadManifestRefusesMissingAndBroken(t *testing.T) {
	_, err := manifest.ReadManifest(filepath.Join(t.TempDir(), "gone.yaml"))
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = manifest.ReadManifest(fixture.WriteManifest(t, t.TempDir(), "id: [\n"))
	require.Error(t, err)
}

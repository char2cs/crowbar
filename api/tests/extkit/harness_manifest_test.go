package extkit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func writeManifest(
	t *testing.T,
	dir string,
	body string,
) string {
	t.Helper()
	path := filepath.Join(dir, "crowbar.extension.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func TestReadManifest(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    extkit.HarnessManifest
		wantErr error
	}{
		{
			name: "wasm defaults",
			body: "id: sample\nversion: 1.2.0\nworld: crowbar:extension/extension@1.0.0\n",
			want: extkit.HarnessManifest{ID: "sample", Version: "1.2.0", World: "crowbar:extension/extension@1.0.0", Wasm: "extension.wasm"},
		},
		{
			name: "wasm named",
			body: "id: sample\nversion: 1.2.0\nwasm: guest.wasm\n",
			want: extkit.HarnessManifest{ID: "sample", Version: "1.2.0", Wasm: "guest.wasm"},
		},
		{name: "no identity", body: "world: w\n", wantErr: extkit.ErrManifestIdentity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extkit.ReadManifest(writeManifest(t, t.TempDir(), tt.body))
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestReadManifestRefusesMissingAndBroken(t *testing.T) {
	_, err := extkit.ReadManifest(filepath.Join(t.TempDir(), "gone.yaml"))
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = extkit.ReadManifest(writeManifest(t, t.TempDir(), "id: [\n"))
	require.Error(t, err)
}

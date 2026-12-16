package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestInstallDescriptors(t *testing.T) {
	source := filepath.Join(t.TempDir(), "acme.yaml")
	require.NoError(t, os.WriteFile(source, []byte("id: acme\n"), 0o600))
	tests := []struct {
		name    string
		sources []string
		want    string
		wantErr error
	}{
		{name: "copied under the engine home", sources: []string{source}, want: "id: acme\n"},
		{name: "none leaves the home untouched"},
		{name: "missing source", sources: []string{filepath.Join(t.TempDir(), "gone.yaml")}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home, err := engine.NewHome(t.TempDir())
			require.NoError(t, err)

			err = engine.InstallDescriptors(home, tc.sources)

			require.ErrorIs(t, err, tc.wantErr)
			installed, readErr := os.ReadFile(filepath.Join(home.Root, ".crowbar", "descriptors", "acme.yaml"))
			if tc.want == "" {
				require.ErrorIs(t, readErr, os.ErrNotExist)
				return
			}
			require.NoError(t, readErr)
			require.Equal(t, tc.want, string(installed))
		})
	}
}

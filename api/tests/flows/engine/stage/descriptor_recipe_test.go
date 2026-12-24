package stage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const baseDescriptor = "id: acme\ndisplay_name: Acme\nevents:\n  keep:\n    out: prompt\n  drop:\n    out: prompt\n"

func TestInstallDescriptors(t *testing.T) {
	tests := []struct {
		name    string
		recipe  string
		base    string
		want    map[string]any
		wantErr error
	}{
		{
			name:   "derived under its own id without the removed key",
			recipe: "from: base.yaml\nset:\n  display_name: Plain\nremove: [events.drop]\n",
			base:   baseDescriptor,
			want:   map[string]any{"id": "derived", "display_name": "Plain", "events": map[string]any{"keep": map[string]any{"out": "prompt"}}},
		},
		{
			name:   "a dotted key sets a nested value",
			recipe: "from: base.yaml\nset: {events.keep.out: reply}\nremove: [events.drop]\n",
			base:   baseDescriptor,
			want:   map[string]any{"id": "derived", "display_name": "Acme", "events": map[string]any{"keep": map[string]any{"out": "reply"}}},
		},
		{
			name:    "missing key to remove",
			recipe:  "from: base.yaml\nremove: [events.gone]\n",
			base:    baseDescriptor,
			wantErr: stage.ErrDescriptorKey,
		},
		{
			name:    "missing key to set",
			recipe:  "from: base.yaml\nset: {nope: x}\n",
			base:    baseDescriptor,
			wantErr: stage.ErrDescriptorKey,
		},
		{
			name:    "base that is not a mapping",
			recipe:  "from: base.yaml\n",
			base:    "- one\n",
			wantErr: stage.ErrDescriptorDoc,
		},
		{
			name:    "missing base",
			recipe:  "from: gone.yaml\n",
			wantErr: os.ErrNotExist,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "derived.yaml")
			require.NoError(t, os.WriteFile(source, []byte(tc.recipe), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "base.yaml"), []byte(tc.base), 0o600))
			home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
			require.NoError(t, err)

			err = stage.InstallDescriptors(home, []string{source})

			require.ErrorIs(t, err, tc.wantErr)
			requireInstalled(t, home, tc.wantErr, tc.want)
		})
	}
}

func requireInstalled(
	t *testing.T,
	home sandbox.Home,
	wantErr error,
	want map[string]any,
) {
	t.Helper()
	installed, readErr := os.ReadFile(filepath.Join(home.Crowbar, "descriptors", "derived.yaml"))
	if wantErr != nil {
		require.ErrorIs(t, readErr, os.ErrNotExist)
		return
	}
	require.NoError(t, readErr)
	var got map[string]any
	require.NoError(t, yaml.Unmarshal(installed, &got))
	require.Equal(t, want, got)
}

func TestInstallDescriptorsWithNoSources(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)

	require.NoError(t, stage.InstallDescriptors(home, nil))
	_, statErr := os.Stat(filepath.Join(home.Crowbar, "descriptors"))
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

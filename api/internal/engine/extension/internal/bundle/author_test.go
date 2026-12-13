package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

type authorCase struct {
	name      string
	installed bool
	manifest  string
	want      string
	wantErr   bool
}

func TestServer_Author(t *testing.T) {
	tests := []authorCase{
		{name: "the author in the current manifest", installed: true, manifest: "id: demo\nauthor: Ada Lovelace\n", want: "Ada Lovelace"},
		{name: "a manifest without an author", installed: true, manifest: "id: demo\n"},
		{name: "not installed"},
		{name: "an unreadable manifest", installed: true, manifest: "author: [", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	if c.installed {
		install(t, unpacker, "1.0.0")
		require.NoError(t, os.WriteFile(filepath.Join(home, "demo", "1.0.0", manifestFile), []byte(c.manifest), 0o600))
	}

	got, err := bundle.NewServer(home, fakeSpecs{}).Author("demo")

	require.Equal(t, c.wantErr, err != nil)
	require.Equal(t, c.want, got)
}

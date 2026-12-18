package fixture

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"

	"github.com/stretchr/testify/require"
)

type fixedLookup struct {
	Dir string
}

func (f fixedLookup) Lookup(
	key string,
) (
	value string,
	set bool,
) {
	return f.Dir, key == envFixtures
}

func loadProtected(
	dir string,
	file string,
) (
	protected []string,
	err error,
) {
	var data MergeRequestData
	err = Fixtures{dir: dir}.Load(file, &data)
	return data.Protected, err
}

func TestOpenFixturesDefaultsUnderHome(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "fixtures", "forge")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "gh.signed-out"), nil, 0o600))
	fixtures := OpenFixtures(invocation.Environment{Home: home, Lookup: fixedLookup{Dir: ""}.Lookup})
	require.True(t, fixtures.SignedOut("gh"))
	require.False(t, fixtures.SignedOut("glab"))
}

func TestOpenFixturesHonoursTheEnvironmentVariable(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "glab.signed-out"), nil, 0o600))
	env := invocation.Environment{Home: t.TempDir(), Lookup: fixedLookup{Dir: dir}.Lookup}
	require.True(t, OpenFixtures(env).SignedOut("glab"))
}

func TestFixturesLoad(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "good.json"), []byte(`{"protected":["a"]}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{"), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "dir.json"), 0o750))
	tests := []struct {
		name      string
		file      string
		protected []string
		fails     bool
	}{
		{name: "present", file: "good.json", protected: []string{"a"}},
		{name: "missing leaves the zero value", file: "absent.json"},
		{name: "malformed", file: "bad.json", fails: true},
		{name: "unreadable", file: "dir.json", fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			protected, err := loadProtected(dir, tt.file)
			require.Equal(t, tt.fails, err != nil)
			require.Equal(t, tt.protected, protected)
		})
	}
}

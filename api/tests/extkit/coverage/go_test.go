package coverage_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestCoverageCountsGoGuests(t *testing.T) {
	const imports = `package main

import (
	witstorage "x/internal/bindings/crowbar/extension/storage"
	"x/internal/bindings/crowbar/extension/process"
)
`
	tests := []struct {
		name    string
		files   map[string]string
		missing []string
	}{
		{
			name:  "calls through an alias and a resource method",
			files: map[string]string{"main.go": imports + "func f() { witstorage.Set(); child.Read() }\n"},
		},
		{
			name:    "a call to a package that was never imported",
			files:   map[string]string{"main.go": "package main\nfunc f() { witstorage.Set(); child.Read() }\n"},
			missing: []string{"import storage::set"},
		},
		{
			name: "generated bindings and tests are not guest calls",
			files: map[string]string{
				"internal/bindings/b.go": imports + "func f() { witstorage.Set(); child.Read() }\n",
				"main_test.go":           imports + "func f() { witstorage.Set(); child.Read() }\n",
			},
			missing: []string{"import storage::set", "import process::read"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := fixture.WriteSample(t, fixture.FullManifest, "", fixture.FullPage)
			writeFiles(t, dir, tt.files)
			wit := fixture.WriteWit(t, "world extension { import storage; import process; }", map[string]string{
				"storage.wit": fixture.FullInterfaces()["storage.wit"],
				"process.wit": fixture.FullInterfaces()["process.wit"],
			})
			err := coverage.Coverage(wit, []string{dir})
			require.ErrorIs(t, err, coverage.ErrUncovered)
			requireListed(t, err, tt.missing)
		})
	}
}

func writeFiles(
	t *testing.T,
	dir string,
	files map[string]string,
) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}
}

func requireListed(
	t *testing.T,
	err error,
	missing []string,
) {
	t.Helper()
	for _, name := range []string{"import storage::set", "import process::read"} {
		if slices.Contains(missing, name) {
			require.ErrorContains(t, err, name)
			continue
		}
		require.NotContains(t, err.Error(), name)
	}
}

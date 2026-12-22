package coverage_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestCoverageReadsTheImportedInterfaces(t *testing.T) {
	sample := fixture.WriteSample(t, fixture.FullManifest, fixture.FullGuest, fixture.FullPage)
	tests := []struct {
		name       string
		world      string
		interfaces map[string]string
		wantErr    string
	}{
		{
			name:       "an imported interface with no file",
			world:      "world extension { import missing; }",
			interfaces: nil,
			wantErr:    "read interface missing",
		},
		{
			name:       "a WASI import is not an interface of the package",
			world:      "world extension { import wasi:random/random@0.2.0; import storage; }",
			interfaces: map[string]string{"storage.wit": fixture.FullInterfaces()["storage.wit"]},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := coverage.Coverage(fixture.WriteWit(t, tt.world, tt.interfaces), []string{sample})
			requireError(t, err, tt.wantErr)
		})
	}
}

func TestCoverageNeedsAWorldFile(t *testing.T) {
	sample := fixture.WriteSample(t, fixture.FullManifest, fixture.FullGuest, fixture.FullPage)
	require.ErrorContains(t, coverage.Coverage(t.TempDir(), []string{sample}), "read world")
}

func requireError(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}

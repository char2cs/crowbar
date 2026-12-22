package coverage_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestCoverage(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		guest    string
		page     string
		missing  []string
	}{
		{name: "a sample that exercises the whole inventory", manifest: fixture.FullManifest, guest: fixture.FullGuest, page: fixture.FullPage},
		{
			name:     "a surface no sample declares",
			manifest: strings.Replace(fixture.FullManifest, "  slots: [new-thread.footer]\n", "", 1),
			guest:    fixture.FullGuest,
			page:     fixture.FullPage,
			missing:  []string{"surface new-thread.footer"},
		},
		{
			name:     "a WIT function no sample calls",
			manifest: fixture.FullManifest,
			guest:    strings.Replace(fixture.FullGuest, "storage::set();", "", 1),
			page:     fixture.FullPage,
			missing:  []string{"import storage::set"},
		},
		{
			name:     "a resource method no sample calls",
			manifest: fixture.FullManifest,
			guest:    strings.Replace(fixture.FullGuest, "child.read();", "", 1),
			page:     fixture.FullPage,
			missing:  []string{"import process::read"},
		},
		{
			name:     "a page that never opens a shell menu",
			manifest: fixture.FullManifest,
			guest:    fixture.FullGuest,
			page:     "request('a');",
			missing:  []string{"surface shell menu from a page"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := coverage.Coverage(fixture.FullWit(t), []string{fixture.WriteSample(t, tt.manifest, tt.guest, tt.page)})
			requireMissing(t, err, tt.missing)
		})
	}
}

func requireMissing(
	t *testing.T,
	err error,
	missing []string,
) {
	t.Helper()
	if len(missing) == 0 {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, coverage.ErrUncovered)
	for _, name := range missing {
		require.ErrorContains(t, err, name)
	}
}

func TestCoverageAcrossSamples(t *testing.T) {
	half := strings.Split(fixture.FullManifest, "contributes:")[0]
	provider := fixture.WriteSample(t, half, fixture.FullGuest, fixture.FullPage)
	rest := "id: rest\nversion: 1.0.0\ncontributes:" + strings.Split(fixture.FullManifest, "contributes:")[1]
	consumer := fixture.WriteSample(t, rest, "", "")
	require.NoError(t, coverage.Coverage(fixture.FullWit(t), []string{provider, consumer}))
}

func TestCoverageOverTheSamples(t *testing.T) {
	var samples []string
	for _, name := range []string{"consumer", "panel", "provider", "workflow"} {
		samples = append(samples, filepath.Join("..", "testdata", name))
	}
	samples = append(samples, filepath.Join("..", "..", "..", "..", "extensions", "git"))
	require.NoError(t, coverage.Coverage(filepath.Join("..", "..", "..", "wit", "crowbar-extension@1"), samples))
}

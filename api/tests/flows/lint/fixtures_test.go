package lint_test

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/lint"
)

const scenarioBody = "id: UF-THR-01\nsurfaces: [shell]\nvariants: [steady]\ngiven:\n  - space: main\n  - provider: claude-echo\nwhen:\n  - key: enter\nthen:\n  - stream: turn.finished\n"

func TestScanFixtures(t *testing.T) {
	tests := []struct {
		name     string
		fixtures fstest.MapFS
		wantErr  error
	}{
		{name: "every fixture present", fixtures: fstest.MapFS{"providers/claude-echo.yaml": {}, "spaces/main/README.md": {}}},
		{name: "missing provider", fixtures: fstest.MapFS{"spaces/main/README.md": {}}, wantErr: lint.ErrMissingFixture},
		{name: "missing space", fixtures: fstest.MapFS{"providers/claude-echo.yaml": {}}, wantErr: lint.ErrMissingFixture},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			scenarios := fstest.MapFS{"THR/UF-THR-01.yaml": {Data: []byte(scenarioBody)}}
			err := lint.ScanFixtures(tc.fixtures, scenarios)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestScanFixturesRejectsAnUnreadableScenario(t *testing.T) {
	scenarios := fstest.MapFS{"THR/UF-THR-01.yaml": {Data: []byte("given: [")}}
	require.Error(t, lint.ScanFixtures(fstest.MapFS{}, scenarios))
}

func TestSuiteFixturesExist(t *testing.T) {
	scenarios, err := fs.Sub(os.DirFS(".."), "scenarios")
	require.NoError(t, err)
	fixtures, err := fs.Sub(os.DirFS(".."), "fixtures")
	require.NoError(t, err)
	require.NoError(t, lint.ScanFixtures(fixtures, scenarios))
}

package coverage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestCoverageLoadsSamples(t *testing.T) {
	bundled := fixture.WriteSample(t, fixture.FullManifest, fixture.FullGuest, "")
	vendored := filepath.Join(bundled, "ui", "node_modules")
	require.NoError(t, os.MkdirAll(vendored, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(vendored, "dep.js"), []byte(fixture.FullPage), 0o600))
	bare := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bare, "crowbar.extension.yaml"), []byte("id: bare\nversion: 1.0.0\n"), 0o600))
	tests := []struct {
		name    string
		dir     string
		wantErr string
	}{
		{name: "a sample with no directory", dir: filepath.Join(bundled, "absent"), wantErr: "load sample"},
		{name: "a bundle under node_modules is not the sample's page", dir: bundled, wantErr: "surface shell menu from a page"},
		{name: "a sample with no guest or page directories", dir: bare, wantErr: "surface page requests"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := coverage.Coverage(fixture.FullWit(t), []string{tt.dir})
			requireError(t, err, tt.wantErr)
		})
	}
}

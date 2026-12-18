package inflight_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

func openRoot(
	t *testing.T,
) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func closedRoot(
	t *testing.T,
) *os.Root {
	t.Helper()
	root := openRoot(t)
	require.NoError(t, root.Close())
	return root
}

func TestInflightMarkerRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		marker inflight.Marker
		expect inflight.Marker
	}{
		{
			name:   "clean",
			marker: inflight.Marker{Clean: true},
			expect: inflight.Marker{Clean: true},
		},
		{
			name:   "running with nothing in flight",
			marker: inflight.Marker{},
			expect: inflight.Marker{},
		},
		{
			name:   "running ids are sorted",
			marker: inflight.Marker{IDs: []domain.ExtensionID{other, git}},
			expect: inflight.Marker{IDs: []domain.ExtensionID{git, other}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := openRoot(t)
			require.NoError(t, inflight.WriteMarker(root, tt.marker))
			got, err := inflight.ReadMarker(root)
			require.NoError(t, err)
			require.Equal(t, tt.expect, got)
		})
	}
}

func TestReadInflightMarkerMissingFileIsClean(t *testing.T) {
	got, err := inflight.ReadMarker(openRoot(t))
	require.NoError(t, err)
	require.True(t, got.Clean)
}

func TestReadInflightMarkerEmptyFileIsAbnormal(t *testing.T) {
	root := openRoot(t)
	require.NoError(t, root.WriteFile(inflight.InflightFile, nil, 0o600))
	got, err := inflight.ReadMarker(root)
	require.NoError(t, err)
	require.False(t, got.Clean)
}

func TestInflightMarkerFailsOnClosedRoot(t *testing.T) {
	root := closedRoot(t)
	require.Error(t, inflight.WriteMarker(root, inflight.Marker{}))
	_, err := inflight.ReadMarker(root)
	require.Error(t, err)
}

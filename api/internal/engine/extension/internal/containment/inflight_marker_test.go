package containment_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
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
		marker containment.InflightMarker
		expect containment.InflightMarker
	}{
		{
			name:   "clean",
			marker: containment.InflightMarker{Clean: true},
			expect: containment.InflightMarker{Clean: true},
		},
		{
			name:   "running with nothing in flight",
			marker: containment.InflightMarker{},
			expect: containment.InflightMarker{},
		},
		{
			name:   "running ids are sorted",
			marker: containment.InflightMarker{IDs: []domain.ExtensionID{other, git}},
			expect: containment.InflightMarker{IDs: []domain.ExtensionID{git, other}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := openRoot(t)
			require.NoError(t, containment.WriteInflightMarker(root, tt.marker))
			got, err := containment.ReadInflightMarker(root)
			require.NoError(t, err)
			require.Equal(t, tt.expect, got)
		})
	}
}

func TestReadInflightMarkerMissingFileIsClean(t *testing.T) {
	got, err := containment.ReadInflightMarker(openRoot(t))
	require.NoError(t, err)
	require.True(t, got.Clean)
}

func TestReadInflightMarkerEmptyFileIsAbnormal(t *testing.T) {
	root := openRoot(t)
	require.NoError(t, root.WriteFile(containment.InflightFile, nil, 0o600))
	got, err := containment.ReadInflightMarker(root)
	require.NoError(t, err)
	require.False(t, got.Clean)
}

func TestInflightMarkerFailsOnClosedRoot(t *testing.T) {
	root := closedRoot(t)
	require.Error(t, containment.WriteInflightMarker(root, containment.InflightMarker{}))
	_, err := containment.ReadInflightMarker(root)
	require.Error(t, err)
}

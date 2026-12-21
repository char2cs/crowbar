package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

func TestPinnedReadsItsOwnRelease(t *testing.T) {
	versions := version.New(t.TempDir())
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("one"), "a.txt": []byte("a1")})
	releaseOf(t, versions, "2.0.0", map[string][]byte{layout.ManifestName: []byte("two")})
	tests := []struct {
		name    string
		pinned  string
		file    string
		want    string
		wantErr bool
	}{
		{name: "manifest of the pinned release", pinned: "1.0.0", file: layout.ManifestName, want: "one"},
		{name: "file of the pinned release", pinned: "1.0.0", file: "a.txt", want: "a1"},
		{name: "manifest of the current release", pinned: "2.0.0", file: layout.ManifestName, want: "two"},
		{name: "file absent from the pinned release", pinned: "2.0.0", file: "a.txt", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pinned := versions.Catalog.Pinned(tt.pinned)

			got, err := pinned.File("demo", tt.file)

			requireFile(t, got, err, tt.want, tt.wantErr)
		})
	}
	manifest, err := versions.Catalog.Pinned("1.0.0").Manifest("demo")
	require.NoError(t, err)
	assert.Equal(t, "one", string(manifest))
}

func requireFile(
	t *testing.T,
	got []byte,
	err error,
	want string,
	wantErr bool,
) {
	t.Helper()
	if wantErr {
		require.ErrorIs(t, err, fault.ErrNotFound)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, want, string(got))
}

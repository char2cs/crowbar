package archive_test

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

type member struct {
	name    string
	content string
}

func zipOf(
	t *testing.T,
	members ...member,
) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range members {
		file, err := writer.Create(entry.name)
		require.NoError(t, err)
		_, err = file.Write([]byte(entry.content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

type testUnzipCase struct {
	name    string
	raw     []byte
	want    map[string][]byte
	wantKey string
}

func TestUnzip(t *testing.T) {
	tests := []testUnzipCase{
		{
			name: "regular files",
			raw:  zipOf(t, member{"a.txt", "one"}, member{"dir/b.txt", "two"}),
			want: map[string][]byte{"a.txt": []byte("one"), "dir/b.txt": []byte("two")},
		},
		{name: "not an archive", raw: []byte("plain"), wantKey: archive.PackageKey},
		{name: "parent path", raw: zipOf(t, member{"../a.txt", "x"}), wantKey: "../a.txt"},
		{name: "backslash", raw: zipOf(t, member{`dir\a.txt`, "x"}), wantKey: `dir\a.txt`},
		{name: "listed twice", raw: zipOf(t, member{"a.txt", "x"}, member{"a.txt", "y"}), wantKey: "a.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testUnzipCase) run(
	t *testing.T,
) {
	got, err := archive.Unzip(tt.raw)

	if tt.wantKey == "" {
		require.NoError(t, err)
		assert.Equal(t, tt.want, got)
		return
	}
	var rejected archive.Rejected
	require.ErrorAs(t, err, &rejected)
	assert.Equal(t, tt.wantKey, rejected.Key)
}

type testManifestOfCase struct {
	name    string
	members map[string][]byte
	want    []byte
	wantErr bool
}

func TestManifestOf(t *testing.T) {
	tests := []testManifestOfCase{
		{name: "present", members: map[string][]byte{layout.ManifestName: []byte("m")}, want: []byte("m")},
		{name: "absent", members: map[string][]byte{"other": []byte("x")}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testManifestOfCase) run(
	t *testing.T,
) {
	got, err := archive.ManifestOf(tt.members)

	if tt.wantErr {
		require.ErrorIs(t, err, archive.ErrRejected)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}

func TestListing(t *testing.T) {
	members, err := archive.Listing(zipOf(t, member{layout.ManifestName, "manifest"}, member{"a", "content"}))

	require.NoError(t, err)
	require.Equal(t, map[string][]byte{layout.ManifestName: []byte("manifest"), "a": nil}, members)

	_, err = archive.Listing([]byte("not a zip"))
	require.ErrorIs(t, err, archive.ErrRejected)
	_, err = archive.Listing(zipOf(t, member{"../a", "x"}))
	require.ErrorIs(t, err, archive.ErrRejected)
}

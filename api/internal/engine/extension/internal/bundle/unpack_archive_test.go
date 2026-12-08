package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestInstall_UnzipRefusals(t *testing.T) {
	tests := []struct {
		name    string
		entries []zipEntry
		wantKey string
	}{
		{name: "path traversal", entries: []zipEntry{{name: "../escape", content: []byte("x")}}, wantKey: "../escape"},
		{name: "absolute path", entries: []zipEntry{{name: "/etc/passwd", content: []byte("x")}}, wantKey: "/etc/passwd"},
		{name: "backslash", entries: []zipEntry{{name: `ui\index.html`, content: []byte("x")}}, wantKey: `ui\index.html`},
		{name: "symlink", entries: []zipEntry{{name: "ui/link", content: []byte("/etc"), mode: fs.ModeSymlink | 0o777}}, wantKey: "ui/link"},
		{name: "duplicate name", entries: []zipEntry{{name: "a", content: []byte("1")}, {name: "a", content: []byte("2")}}, wantKey: "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, home := newUnpacker(t, &fakeCompiler{})

			_, err := unpacker.Install(context.Background(), write(t, archive(t, tt.entries)))

			var bad bundle.UnpackRejected
			require.ErrorAs(t, err, &bad)
			require.Equal(t, tt.wantKey, bad.Key)
			require.NoDirExists(t, filepath.Join(home, "demo"))
		})
	}
}

func TestInstall_RefusesUnpackBomb(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	member, err := writer.CreateRaw(&zip.FileHeader{
		Name:               "bomb",
		Method:             zip.Deflate,
		CompressedSize64:   4,
		UncompressedSize64: 1 << 30,
	})
	require.NoError(t, err)
	_, err = member.Write([]byte{0, 0, 0, 0})
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err = unpacker.Install(context.Background(), write(t, buffer.Bytes()))

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
}

func TestInstall_DirectoryEntriesAreIgnored(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})
	data := good("1.0.0").build(t)
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	_, err = writer.Create("ui/")
	require.NoError(t, err)
	for _, entry := range reader.File {
		require.NoError(t, writer.Copy(entry))
	}
	require.NoError(t, writer.Close())

	_, err = unpacker.Install(context.Background(), write(t, buffer.Bytes()))

	require.NoError(t, err)
}

func FuzzInstall_Unzip(f *testing.F) {
	f.Add([]byte("PK\x03\x04"))
	f.Add([]byte{})
	f.Add(archiveSeed(f))
	f.Fuzz(func(
		t *testing.T,
		data []byte,
	) {
		unpacker, _ := newUnpacker(t, &fakeCompiler{})

		_, err := unpacker.Install(context.Background(), write(t, data))
		if err != nil {
			return
		}
		require.NotEmpty(t, current(t, unpacker))
	})
}

func archiveSeed(
	f *testing.F,
) []byte {
	f.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	member, err := writer.Create(manifestFile)
	require.NoError(f, err)
	_, err = member.Write([]byte(`{"ID":"demo","Version":"1.0.0","Wasm":"extension.wasm","Files":{}}`))
	require.NoError(f, err)
	require.NoError(f, writer.Close())
	return buffer.Bytes()
}

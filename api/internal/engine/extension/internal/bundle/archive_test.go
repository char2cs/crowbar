package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/stretchr/testify/require"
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

func TestInstall_VerifyRefusals(t *testing.T) {
	tests := []struct {
		name    string
		fixture fixture
		wantKey string
	}{
		{name: "digest mismatch", fixture: fixture{id: "demo", version: "1.0.0", corrupt: map[string]string{indexFile: "tampered"}}, wantKey: indexFile},
		{name: "file missing from package", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{assetFile}}, wantKey: assetFile},
		{name: "file extra to files", fixture: fixture{id: "demo", version: "1.0.0", extra: map[string]string{"stray.txt": "x"}}, wantKey: "stray.txt"},
		{name: "manifest missing", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{manifestFile}}, wantKey: manifestFile},
		{name: "component missing", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{wasmFile}}, wantKey: wasmFile},
		{name: "id not an extension id", fixture: fixture{id: "../evil", version: "1.0.0"}, wantKey: manifestFile},
		{name: "version with a separator", fixture: fixture{id: "demo", version: "1/0"}, wantKey: "demo"},
		{name: "hidden version", fixture: fixture{id: "demo", version: ".unpack-x"}, wantKey: "demo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler := &fakeCompiler{}
			unpacker, _ := newUnpacker(t, compiler)
			fix := tt.fixture
			fix.wasm = "wasm-"

			_, err := unpacker.Install(context.Background(), write(t, fix.build(t)))

			var bad bundle.UnpackRejected
			require.ErrorAs(t, err, &bad)
			require.Equal(t, tt.wantKey, bad.Key)
			require.Empty(t, compiler.seen)
		})
	}
}

func TestUnpackRejected(t *testing.T) {
	err := bundle.UnpackRejected{Key: "ui/index.html", Reason: "sha256 differs from files"}

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
	require.Contains(t, err.Error(), "ui/index.html: sha256 differs from files")
}

func TestInstall_UnpacksEveryFileIntoItsVersionDirectory(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")

	tests := []struct {
		name string
		want string
	}{
		{name: wasmFile, want: "wasm-1.0.0"},
		{name: indexFile, want: "<html>1.0.0</html>"},
		{name: assetFile, want: "console.log(1)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := os.ReadFile(filepath.Join(home, "demo", "1.0.0", tt.name))

			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
	require.FileExists(t, filepath.Join(home, "demo", "1.0.0", manifestFile))
}

func TestInstall_LeavesNoPartialDirectoryBehind(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")

	entries, err := os.ReadDir(filepath.Join(home, "demo"))

	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	require.ElementsMatch(t, []string{".current", "1.0.0"}, names)
}

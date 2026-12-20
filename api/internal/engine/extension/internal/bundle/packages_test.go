package bundle_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
)

func TestRecover(t *testing.T) {
	tests := []struct {
		name string
		gone []string
		kept []string
	}{
		{name: "empty home"},
		{
			name: "removes partial unpacks and temp files",
			gone: []string{"demo/.unpack-1/x", "demo/.tmp-2", "incoming/.tmp-3"},
			kept: []string{"demo/1.0.0/keep"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			seedAll(t, home, tt.gone)
			seedAll(t, home, tt.kept)

			require.NoError(t, bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}).Recover())

			requireGone(t, home, tt.gone)
			requireKept(t, home, tt.kept)
		})
	}
}

func seedAll(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		leave(t, home, rel)
	}
}

func requireGone(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		require.NoFileExists(t, filepath.Join(home, rel))
	}
}

func requireKept(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		require.FileExists(t, filepath.Join(home, rel))
	}
}

func TestRecover_MissingHome(t *testing.T) {
	unpacker := bundle.NewUnpacker(filepath.Join(t.TempDir(), "absent"), fakeSpecs{}, &fakeCompiler{})

	require.NoError(t, unpacker.Recover())
}

func TestRecover_HomeIsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))

	require.Error(t, bundle.NewUnpacker(path, fakeSpecs{}, &fakeCompiler{}).Recover())
}

func TestVersions_UpdateRollbackSettle(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, write(t, good("1.0.0").build(t)))
	require.NoError(t, err)
	_, err = stage.Install(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	current, err := stage.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "2.0.0", current)
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))

	require.NoError(t, stage.Rollback("demo"))
	current, err = stage.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "1.0.0", current)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
	require.ErrorIs(t, stage.Rollback("demo"), model.ErrNotFound)

	_, err = stage.Install(ctx, write(t, good("3.0.0").build(t)))
	require.NoError(t, err)
	require.NoError(t, stage.Settle("demo"))
	require.NoDirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.DirExists(t, filepath.Join(home, "demo", "3.0.0"))
	require.ErrorIs(t, stage.Rollback("demo"), model.ErrNotFound)
}

func TestVersions_UnknownExtension(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})

	_, err := stage.Current("absent")

	require.ErrorIs(t, err, model.ErrNotFound)
	require.ErrorIs(t, stage.Rollback("absent"), model.ErrNotFound)
	require.ErrorIs(t, stage.Settle("absent"), model.ErrNotFound)
}

func TestVersions_RemoveDeletesEveryVersion(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, write(t, good("1.0.0").build(t)))
	require.NoError(t, err)
	_, err = stage.Install(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	require.NoError(t, stage.Remove("demo"))

	require.NoDirExists(t, filepath.Join(home, "demo"))
	_, err = stage.Current("demo")
	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestVersions_ActivateMovesThePointerAndKeepsThePrevious(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	require.NoError(t, stage.Activate("demo", "2.0.0"))

	require.Equal(t, "2.0.0", current(t, stage))
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.NoError(t, stage.Rollback("demo"))
	require.Equal(t, "1.0.0", current(t, stage))
}

func TestVersions_Discard(t *testing.T) {
	tests := []struct {
		name    string
		version string
		check   func(t require.TestingT, path string, msgAndArgs ...any)
	}{
		{"removes a staged version nothing points to", "2.0.0", require.NoDirExists},
		{"keeps the version the pointer names", "1.0.0", require.DirExists},
		{"ignores a version that is absent", "9.0.0", require.NoDirExists},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage, home := newUnpacker(t, &fakeCompiler{})
			install(t, stage, "1.0.0")
			_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
			require.NoError(t, err)

			require.NoError(t, stage.Discard("demo", tt.version))

			tt.check(t, filepath.Join(home, "demo", tt.version))
		})
	}
}

func TestFile_Reads(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "listed file", file: indexFile, want: "<html>1.0.0</html>"},
		{name: "component", file: wasmFile, want: "wasm-1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.File("demo", tt.file)

			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestFile_Refuses(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		id   extension.ID
		file string
		want error
	}{
		{name: "missing file", id: "demo", file: "tools/none.schema.json", want: model.ErrNotFound},
		{name: "parent segment", id: "demo", file: "../x", want: model.ErrInvalid},
		{name: "absolute", id: "demo", file: "/etc/passwd", want: model.ErrInvalid},
		{name: "unknown extension", id: "absent", file: indexFile, want: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := stage.File(tt.id, tt.file)

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")

	got, err := stage.Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), `"ID":"demo"`)
	_, err = stage.Manifest("absent")
	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestPinned(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)
	tests := []struct {
		name    string
		version string
		file    string
		want    string
		is      error
	}{
		{"reads a file of the pinned staged version", "2.0.0", wasmFile, "wasm-2.0.0", nil},
		{"reads a file of the current version", "1.0.0", wasmFile, "wasm-1.0.0", nil},
		{"refuses a path that climbs out", "2.0.0", "../x", "", model.ErrInvalid},
		{"reports a missing file", "2.0.0", "absent", "", model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.Pinned(tt.version).File("demo", tt.file)

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestPinned_ManifestIsTheVersionsManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(context.Background(), write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	got, err := stage.Pinned("2.0.0").Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), "2.0.0")
}

func serving(
	t *testing.T,
	versions ...fixture,
) serve.Server {
	t.Helper()
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	for _, held := range versions {
		install(t, unpacker, held.version)
	}
	return serve.New(home, fakeSpecs{})
}

func readAll(
	t *testing.T,
	server serve.Server,
	rel string,
) string {
	t.Helper()
	file, err := server.Open("demo", rel)
	require.NoError(t, err)
	got, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	return string(got)
}

func TestServer_Open(t *testing.T) {
	server := serving(t, good("1.0.0"))
	tests := []struct {
		name string
		rel  string
		want string
	}{
		{name: "entry file", rel: "index.html", want: "<html>1.0.0</html>"},
		{name: "nested file", rel: "assets/app.js", want: "console.log(1)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, readAll(t, server, tt.rel))
		})
	}
}

func TestServer_OpenRefusals(t *testing.T) {
	server := serving(t, good("1.0.0"))
	tests := []struct {
		name    string
		rel     string
		wantErr error
	}{
		{name: "traversal", rel: "../extension.wasm", wantErr: model.ErrInvalid},
		{name: "deep traversal", rel: "assets/../../extension.wasm", wantErr: model.ErrInvalid},
		{name: "absolute", rel: "/index.html", wantErr: model.ErrInvalid},
		{name: "backslash", rel: `assets\app.js`, wantErr: model.ErrInvalid},
		{name: "empty", rel: "", wantErr: model.ErrInvalid},
		{name: "dot", rel: ".", wantErr: model.ErrInvalid},
		{name: "missing", rel: "nope.html", wantErr: model.ErrNotFound},
		{name: "directory", rel: "assets", wantErr: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := server.Open("demo", tt.rel)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestServer_OpenUnknownExtension(t *testing.T) {
	server := serving(t)

	_, err := server.Open("absent", "index.html")

	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestServer_OpenServesTheCurrentVersion(t *testing.T) {
	server := serving(t, good("1.0.0"), good("2.0.0"))

	require.Equal(t, "<html>2.0.0</html>", readAll(t, server, "index.html"))
}

func TestServer_OpenPackageWithoutUI(t *testing.T) {
	headless := good("1.0.0")
	headless.headless = true
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	_, err := unpacker.Install(t.Context(), write(t, headless.build(t)))
	require.NoError(t, err)
	server := serve.New(home, fakeSpecs{})

	_, openErr := server.Open("demo", "index.html")
	digest, digestErr := server.UIDigest("demo")

	require.ErrorIs(t, openErr, model.ErrNotFound)
	require.NoError(t, digestErr)
	require.Empty(t, digest)
}

func TestServer_UIDigest(t *testing.T) {
	server := serving(t, good("1.0.0"))

	digest, err := server.UIDigest("demo")

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		indexFile: sum([]byte("<html>1.0.0</html>")),
		assetFile: sum([]byte("console.log(1)")),
	}, digest)
}

func TestServer_UIDigestUnknownExtension(t *testing.T) {
	server := serving(t)

	_, err := server.UIDigest("absent")

	require.ErrorIs(t, err, model.ErrNotFound)
}

type authorCase struct {
	name      string
	installed bool
	manifest  string
	want      string
	wantErr   bool
}

func TestServer_Author(t *testing.T) {
	tests := []authorCase{
		{name: "the author in the current manifest", installed: true, manifest: "id: demo\nauthor: Ada Lovelace\n", want: "Ada Lovelace"},
		{name: "a manifest without an author", installed: true, manifest: "id: demo\n"},
		{name: "not installed"},
		{name: "an unreadable manifest", installed: true, manifest: "author: [", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	if c.installed {
		install(t, unpacker, "1.0.0")
		require.NoError(t, os.WriteFile(filepath.Join(home, "demo", "1.0.0", manifestFile), []byte(c.manifest), 0o600))
	}

	got, err := serve.New(home, fakeSpecs{}).Author("demo")

	require.Equal(t, c.wantErr, err != nil)
	require.Equal(t, c.want, got)
}

package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

func TestInstall(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)
	pkg := good("1.0.0").build(t)

	got, err := unpacker.Install(context.Background(), pkg)

	require.NoError(t, err)
	require.Equal(t, extension.ID("demo"), got.ID)
	require.Equal(t, "1.0.0", got.Version)
	require.Equal(t, sum(pkg), got.Digest)
	require.Equal(t, [][]byte{[]byte("wasm-1.0.0")}, compiler.seen)
	require.FileExists(t, filepath.Join(home, "demo", "1.0.0", wasmFile))
	require.Equal(t, "1.0.0", current(t, unpacker))
}

func TestInstall_NotAZip(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Install(context.Background(), []byte("not a zip"))

	require.ErrorIs(t, err, archive.ErrRejected)
}

func TestInstall_MissingFile(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Stage(context.Background(), filepath.Join(t.TempDir(), "absent"))

	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestInstall_RefusesOversizePackage(t *testing.T) {
	path := sparse(t, 32<<20+1)
	tests := []struct {
		name    string
		install func(unpacker bundle.Unpacker) error
	}{
		{name: "a file", install: func(unpacker bundle.Unpacker) error {
			_, err := unpacker.Stage(context.Background(), path)
			return err
		}},
		{name: "bytes", install: func(unpacker bundle.Unpacker) error {
			_, err := unpacker.Install(context.Background(), make([]byte, 32<<20+1))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler := &fakeCompiler{}
			unpacker, home := newUnpacker(t, compiler)

			err := tt.install(unpacker)

			require.ErrorIs(t, err, archive.ErrRejected)
			require.Empty(t, compiler.seen)
			require.NoDirExists(t, filepath.Join(home, "demo"))
		})
	}
}

func TestInstall_MatchesStagingTheFileAndActivating(t *testing.T) {
	pkg := good("1.0.0").build(t)
	fromBytes, bytesHome := newUnpacker(t, &fakeCompiler{})
	fromFile, fileHome := newUnpacker(t, &fakeCompiler{})

	got, err := fromBytes.Install(context.Background(), pkg)
	require.NoError(t, err)
	want, err := fromFile.Stage(context.Background(), write(t, pkg))
	require.NoError(t, err)
	require.NoError(t, fromFile.Rotation.Activate(want.ID, want.Version))

	require.Equal(t, want, got)
	require.Equal(t, treeOf(t, fileHome), treeOf(t, bytesHome))
}

func treeOf(
	t *testing.T,
	home string,
) (
	tree map[string]string,
) {
	t.Helper()
	tree = map[string]string{}
	require.NoError(t, fs.WalkDir(os.DirFS(home), ".", func(
		name string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(home, name))
		tree[name] = string(content)
		return err
	}))
	return tree
}

func TestBundledInstall_AFailedRepairKeepsTheCurrentVersion(t *testing.T) {
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{})
	pkg := bundledPackage(t, "git", "1.0.0")
	_, err := unpacker.Install(context.Background(), pkg)
	require.NoError(t, err)
	require.NoError(t, unpacker.Rotation.Activate("git", "1.0.0"))
	wasm := filepath.Join(home, "git", "1.0.0", wasmFile)
	require.NoError(t, os.Truncate(wasm, 0))
	failing := bundle.NewBundledUnpacker(home, fakeSpecs{}, &fakeCompiler{err: os.ErrInvalid}, "git")

	_, err = failing.Install(context.Background(), pkg)

	require.ErrorIs(t, err, archive.ErrRejected)
	got, readErr := os.ReadFile(wasm)
	require.NoError(t, readErr)
	require.Equal(t, "wasm-1.0.0", string(got))
}

func sparse(
	t *testing.T,
	size int64,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "big.crowbar-ext")
	big, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, big.Truncate(size))
	require.NoError(t, big.Close())
	return path
}

func TestInstall_CompileFailure(t *testing.T) {
	tests := []struct {
		name  string
		prior string
	}{
		{name: "first install leaves nothing current"},
		{name: "update keeps the old version current", prior: "1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, home := newUnpacker(t, &fakeCompiler{})
			installPrior(t, unpacker, tt.prior)
			failing := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{err: os.ErrInvalid}, nil)

			_, err := failing.Install(context.Background(), good("2.0.0").build(t))

			require.ErrorIs(t, err, archive.ErrRejected)
			require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
			version, currentErr := failing.Catalog.Current("demo")
			require.Equal(t, tt.prior, version)
			require.Equal(t, tt.prior == "", currentErr != nil)
		})
	}
}

func TestInstall_CancelledCompileIsNotRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	unpacker, _ := newUnpacker(t, &fakeCompiler{err: context.Canceled})

	_, err := unpacker.Install(ctx, good("1.0.0").build(t))

	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, archive.ErrRejected)
}

func TestInstall_SpecErrorPassesThrough(t *testing.T) {
	unpacker := bundle.NewUnpacker(t.TempDir(), failingSpecs{}, &fakeCompiler{}, nil)

	_, err := unpacker.Install(context.Background(), good("1.0.0").build(t))

	require.ErrorIs(t, err, os.ErrInvalid)
}

func TestInstall_SameVersionTwiceIsIdempotent(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})
	pkg := good("1.0.0").build(t)

	first, err := unpacker.Install(context.Background(), pkg)
	require.NoError(t, err)
	second, err := unpacker.Install(context.Background(), pkg)

	require.NoError(t, err)
	require.Equal(t, first, second)
}

func TestInstall_ReplacesLeftoverSameVersionDir(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")
	dying := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{dies: true}, nil)
	var done sync.WaitGroup
	done.Go(func() {
		_, _ = dying.Install(context.Background(), good("2.0.0").build(t))
	})
	done.Wait()
	other := good("2.0.0")
	other.wasm = "other-"

	_, err := unpacker.Install(context.Background(), other.build(t))

	require.NoError(t, err)
	require.Equal(t, "2.0.0", current(t, unpacker))
	for name, want := range other.files() {
		got, readErr := os.ReadFile(filepath.Join(home, "demo", "2.0.0", name))
		require.NoError(t, readErr)
		require.Equal(t, want, string(got))
	}
}

func TestInstall_ReinstallingThePreviousVersionKeepsItOnFailure(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")
	install(t, unpacker, "2.0.0")
	failing := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{err: errors.New("bad wasm")}, nil)

	_, err := failing.Install(context.Background(), good("1.0.0").build(t))

	require.Error(t, err)
	require.Equal(t, "2.0.0", current(t, unpacker))
	for name, want := range good("1.0.0").files() {
		got, readErr := os.ReadFile(filepath.Join(home, "demo", "1.0.0", name))
		require.NoError(t, readErr)
		require.Equal(t, want, string(got))
	}
}

func TestInstall_KillAtEachStepLeavesOldOrNew(t *testing.T) {
	tests := []struct {
		name     string
		crash    func(t *testing.T, home string)
		wantLive string
	}{
		{name: "killed while compiling after unpack", crash: killWhileCompiling, wantLive: "1.0.0"},
		{name: "killed half way through unpack", crash: killHalfWayThroughUnpack, wantLive: "1.0.0"},
		{name: "killed while writing the pointer", crash: killWhileWritingPointer, wantLive: "1.0.0"},
		{name: "killed after the swap", crash: finishUpdate, wantLive: "2.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, home := newUnpacker(t, &fakeCompiler{})
			install(t, unpacker, "1.0.0")
			tt.crash(t, home)

			restarted := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}, nil)

			require.Equal(t, tt.wantLive, current(t, restarted))
			require.NoError(t, restarted.Removal.Recover())
			install(t, restarted, "2.0.0")
			require.Equal(t, "2.0.0", current(t, restarted))
		})
	}
}

func killWhileCompiling(
	t *testing.T,
	home string,
) {
	t.Helper()
	dying := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{dies: true}, nil)
	pkg := good("2.0.0").build(t)
	var done sync.WaitGroup
	done.Go(func() {
		_, _ = dying.Install(context.Background(), pkg)
	})
	done.Wait()
	require.DirExists(t, filepath.Join(home, "demo", "2.0.0"))
}

func finishUpdate(
	t *testing.T,
	home string,
) {
	t.Helper()
	install(t, bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}, nil), "2.0.0")
}

func installPrior(
	t *testing.T,
	unpacker bundle.Unpacker,
	version string,
) {
	t.Helper()
	if version != "" {
		install(t, unpacker, version)
	}
}

func leave(
	t *testing.T,
	home string,
	rel string,
) {
	t.Helper()
	path := filepath.Join(home, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
}

func killHalfWayThroughUnpack(
	t *testing.T,
	home string,
) {
	t.Helper()
	leave(t, home, filepath.Join("demo", ".unpack-123", "partial"))
}

func killWhileWritingPointer(
	t *testing.T,
	home string,
) {
	t.Helper()
	leave(t, home, filepath.Join("demo", ".tmp-456"))
}

func TestStage(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")

	staged, err := unpacker.Stage(context.Background(), write(t, good("2.0.0").build(t)))

	require.NoError(t, err)
	require.Equal(t, "2.0.0", staged.Version)
	require.FileExists(t, filepath.Join(home, "demo", "2.0.0", wasmFile))
	require.Equal(t, "1.0.0", current(t, unpacker))
}

func TestStage_CompileFailureLeavesNothingStaged(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)
	install(t, unpacker, "1.0.0")
	compiler.err = errors.New("bad component")

	_, err := unpacker.Stage(context.Background(), write(t, good("2.0.0").build(t)))

	require.ErrorIs(t, err, archive.ErrRejected)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
}

func TestInspectReadsTheIdentityWithoutUnpacking(t *testing.T) {
	data := good("1.2.0").build(t)
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)

	got, err := unpacker.Inspect(t.Context(), write(t, data))

	require.NoError(t, err)
	require.Equal(t, unpack.Result{ID: extension.ID("demo"), Version: "1.2.0", Digest: sum(data)}, got)
	require.Empty(t, compiler.seen)
	require.NoDirExists(t, home+"/demo")
}

func TestInspectRefusesWhatInstallRefuses(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "not an archive", data: []byte("nope")},
		{name: "a file with the wrong digest", data: fixture{id: "demo", version: "1.0.0", wasm: "wasm-", corrupt: map[string]string{wasmFile: "tampered"}}.build(t)},
		{name: "the reserved id", data: fixture{id: "git", version: "1.0.0", wasm: "wasm-"}.build(t)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unpacker, _ := newUnpacker(t, &fakeCompiler{})

			_, err := unpacker.Inspect(t.Context(), write(t, tc.data))

			require.Error(t, err)
		})
	}
}

func TestInspectHonoursACancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Inspect(ctx, write(t, good("1.0.0").build(t)))

	require.ErrorIs(t, err, context.Canceled)
}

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

			_, err := unpacker.Install(context.Background(), zipped(t, tt.entries))

			var bad archive.Rejected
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

	_, err = unpacker.Install(context.Background(), buffer.Bytes())

	require.ErrorIs(t, err, archive.ErrRejected)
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

	_, err = unpacker.Install(context.Background(), buffer.Bytes())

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

		_, err := unpacker.Install(context.Background(), data)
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

			_, err := unpacker.Install(context.Background(), fix.build(t))

			var bad archive.Rejected
			require.ErrorAs(t, err, &bad)
			require.Equal(t, tt.wantKey, bad.Key)
			require.Empty(t, compiler.seen)
		})
	}
}

func TestUnpackRejected(t *testing.T) {
	err := archive.Rejected{Key: "ui/index.html", Reason: "sha256 differs from files"}

	require.ErrorIs(t, err, archive.ErrRejected)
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

func TestInstalled(t *testing.T) {
	t.Run("missing home", func(t *testing.T) {
		stage := bundle.NewUnpacker(filepath.Join(t.TempDir(), "none"), fakeSpecs{}, &fakeCompiler{}, nil)

		ids, err := stage.Catalog.Installed()

		require.NoError(t, err)
		require.Empty(t, ids)
	})
	t.Run("lists extensions with a current version", func(t *testing.T) {
		stage, home := newUnpacker(t, &fakeCompiler{})
		install(t, stage, "1.0.0")
		require.NoError(t, os.MkdirAll(filepath.Join(home, "stray"), 0o700))
		require.NoError(t, os.MkdirAll(filepath.Join(home, ".unpack-x"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(home, "file"), nil, 0o600))

		ids, err := stage.Catalog.Installed()

		require.NoError(t, err)
		require.Equal(t, []extension.ID{"demo"}, ids)
	})
}

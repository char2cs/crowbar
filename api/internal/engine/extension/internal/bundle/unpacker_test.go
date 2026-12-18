package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

const (
	manifestFile = "crowbar.extension.yaml"
	wasmFile     = "extension.wasm"
	indexFile    = "ui/index.html"
	assetFile    = "ui/assets/app.js"
)

type fakeSpecs struct{}

func (fakeSpecs) Decode(
	manifest []byte,
) (
	spec bundle.UnpackSpec,
	err error,
) {
	err = json.Unmarshal(manifest, &spec)
	return spec, err
}

type failingSpecs struct{}

func (failingSpecs) Decode(
	[]byte,
) (
	bundle.UnpackSpec,
	error,
) {
	return bundle.UnpackSpec{}, os.ErrInvalid
}

type fakeCompiler struct {
	err  error
	dies bool
	seen [][]byte
}

func (c *fakeCompiler) Compile(
	_ context.Context,
	wasm []byte,
) (
	loader.Module,
	error,
) {
	c.seen = append(c.seen, wasm)
	if c.dies {
		goruntime.Goexit()
	}
	return nil, c.err
}

type zipEntry struct {
	name    string
	content []byte
	mode    fs.FileMode
}

type fixture struct {
	id       string
	version  string
	extra    map[string]string
	omit     []string
	corrupt  map[string]string
	wasm     string
	headless bool
}

func good(
	version string,
) fixture {
	return fixture{id: "demo", version: version, wasm: "wasm-"}
}

func (f fixture) files() (
	files map[string]string,
) {
	files = map[string]string{wasmFile: f.wasm + f.version}
	if f.headless {
		return files
	}
	files[indexFile] = "<html>" + f.version + "</html>"
	files[assetFile] = "console.log(1)"
	return files
}

func (f fixture) build(
	t *testing.T,
) []byte {
	t.Helper()
	files := f.files()
	digests := make(map[string]string, len(files))
	for name, content := range files {
		digests[name] = sum([]byte(content))
	}
	manifest, err := json.Marshal(bundle.UnpackSpec{ID: f.id, Version: f.version, Wasm: wasmFile, Files: digests})
	require.NoError(t, err)
	entries := []zipEntry{{name: manifestFile, content: manifest}}
	for name, content := range files {
		entries = append(entries, zipEntry{name: name, content: []byte(content)})
	}
	for name, content := range f.extra {
		entries = append(entries, zipEntry{name: name, content: []byte(content)})
	}
	return archive(t, f.shape(entries))
}

func (f fixture) shape(
	entries []zipEntry,
) (
	shaped []zipEntry,
) {
	for _, entry := range entries {
		if slices.Contains(f.omit, entry.name) {
			continue
		}
		if replaced, bad := f.corrupt[entry.name]; bad {
			entry.content = []byte(replaced)
		}
		shaped = append(shaped, entry)
	}
	return shaped
}

func sum(
	data []byte,
) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func archive(
	t *testing.T,
	entries []zipEntry,
) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		header.SetMode(entry.mode)
		member, err := writer.CreateHeader(header)
		require.NoError(t, err)
		_, err = member.Write(entry.content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func write(
	t *testing.T,
	data []byte,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "name-1.0.0.crowbar-ext")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}

func newUnpacker(
	t *testing.T,
	compiler *fakeCompiler,
) (
	unpacker *bundle.Unpacker,
	home string,
) {
	t.Helper()
	home = t.TempDir()
	return bundle.NewUnpacker(home, fakeSpecs{}, compiler), home
}

func install(
	t *testing.T,
	unpacker *bundle.Unpacker,
	version string,
) bundle.Unpacked {
	t.Helper()
	unpacked, err := unpacker.Install(context.Background(), write(t, good(version).build(t)))
	require.NoError(t, err)
	return unpacked
}

func current(
	t *testing.T,
	unpacker *bundle.Unpacker,
) string {
	t.Helper()
	version, err := unpacker.Current("demo")
	require.NoError(t, err)
	return version
}

func TestInstall(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)
	path := write(t, good("1.0.0").build(t))

	got, err := unpacker.Install(context.Background(), path)

	require.NoError(t, err)
	require.Equal(t, domain.ExtensionID("demo"), got.ID)
	require.Equal(t, "1.0.0", got.Version)
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, sum(raw), got.Digest)
	require.Equal(t, [][]byte{[]byte("wasm-1.0.0")}, compiler.seen)
	require.FileExists(t, filepath.Join(home, "demo", "1.0.0", wasmFile))
	require.Equal(t, "1.0.0", current(t, unpacker))
}

func TestInstall_NotAZip(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Install(context.Background(), write(t, []byte("not a zip")))

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
}

func TestInstall_MissingFile(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Install(context.Background(), filepath.Join(t.TempDir(), "absent"))

	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestInstall_RefusesOversizePackage(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)
	path := sparse(t, 32<<20+1)

	_, err := unpacker.Install(context.Background(), path)

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
	require.Empty(t, compiler.seen)
	require.NoDirExists(t, filepath.Join(home, "demo"))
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
			failing := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{err: os.ErrInvalid})

			_, err := failing.Install(context.Background(), write(t, good("2.0.0").build(t)))

			require.ErrorIs(t, err, bundle.ErrUnpackRejected)
			require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
			version, currentErr := failing.Current("demo")
			require.Equal(t, tt.prior, version)
			require.Equal(t, tt.prior == "", currentErr != nil)
		})
	}
}

func TestInstall_CancelledCompileIsNotRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	unpacker, _ := newUnpacker(t, &fakeCompiler{err: context.Canceled})

	_, err := unpacker.Install(ctx, write(t, good("1.0.0").build(t)))

	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, bundle.ErrUnpackRejected)
}

func TestInstall_SpecErrorPassesThrough(t *testing.T) {
	unpacker := bundle.NewUnpacker(t.TempDir(), failingSpecs{}, &fakeCompiler{})

	_, err := unpacker.Install(context.Background(), write(t, good("1.0.0").build(t)))

	require.ErrorIs(t, err, os.ErrInvalid)
}

func TestInstall_SameVersionTwiceIsIdempotent(t *testing.T) {
	unpacker, _ := newUnpacker(t, &fakeCompiler{})
	path := write(t, good("1.0.0").build(t))

	first, err := unpacker.Install(context.Background(), path)
	require.NoError(t, err)
	second, err := unpacker.Install(context.Background(), path)

	require.NoError(t, err)
	require.Equal(t, first, second)
}

func TestInstall_ReplacesLeftoverSameVersionDir(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")
	dying := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{dies: true})
	var done sync.WaitGroup
	done.Go(func() {
		_, _ = dying.Install(context.Background(), write(t, good("2.0.0").build(t)))
	})
	done.Wait()
	other := good("2.0.0")
	other.wasm = "other-"

	_, err := unpacker.Install(context.Background(), write(t, other.build(t)))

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
	failing := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{err: errors.New("bad wasm")})

	_, err := failing.Install(context.Background(), write(t, good("1.0.0").build(t)))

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

			restarted := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{})

			require.Equal(t, tt.wantLive, current(t, restarted))
			require.NoError(t, restarted.Recover())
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
	dying := bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{dies: true})
	path := write(t, good("2.0.0").build(t))
	var done sync.WaitGroup
	done.Go(func() {
		_, _ = dying.Install(context.Background(), path)
	})
	done.Wait()
	require.DirExists(t, filepath.Join(home, "demo", "2.0.0"))
}

func finishUpdate(
	t *testing.T,
	home string,
) {
	t.Helper()
	install(t, bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}), "2.0.0")
}

func installPrior(
	t *testing.T,
	unpacker *bundle.Unpacker,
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

func TestInstall_ReservedID(t *testing.T) {
	user := func(home string) *bundle.Unpacker { return bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}) }
	bundled := func(home string) *bundle.Unpacker {
		return bundle.NewBundledUnpacker(home, fakeSpecs{}, &fakeCompiler{})
	}
	tests := []struct {
		name  string
		build func(home string) *bundle.Unpacker
		id    string
		check func(t *testing.T, err error, home string, id string)
	}{
		{name: "user package with the reserved id is refused", build: user, id: "git", check: requireRefused},
		{name: "user package with another id installs", build: user, id: "demo", check: requireAdmitted},
		{name: "bundled package with the reserved id installs", build: bundled, id: "git", check: requireAdmitted},
		{name: "bundled package with another id is refused", build: bundled, id: "demo", check: requireRefused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			pkg := write(t, fixture{id: tt.id, version: "1.0.0", wasm: "wasm-"}.build(t))
			_, err := tt.build(home).Install(context.Background(), pkg)
			tt.check(t, err, home, tt.id)
		})
	}
}

func requireRefused(
	t *testing.T,
	err error,
	home string,
	id string,
) {
	t.Helper()
	require.ErrorAs(t, err, &bundle.UnpackRejected{})
	require.NoDirExists(t, filepath.Join(home, id))
}

func requireAdmitted(
	t *testing.T,
	err error,
	_ string,
	_ string,
) {
	t.Helper()
	require.NoError(t, err)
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

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
}

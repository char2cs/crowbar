package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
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
	spec unpack.Spec,
	err error,
) {
	err = json.Unmarshal(manifest, &spec)
	return spec, err
}

type failingSpecs struct{}

func (failingSpecs) Decode(
	[]byte,
) (
	unpack.Spec,
	error,
) {
	return unpack.Spec{}, os.ErrInvalid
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
	runtime.Module,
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
	manifest, err := json.Marshal(unpack.Spec{ID: f.id, Version: f.version, Wasm: wasmFile, Files: digests})
	require.NoError(t, err)
	entries := []zipEntry{{name: manifestFile, content: manifest}}
	for name, content := range files {
		entries = append(entries, zipEntry{name: name, content: []byte(content)})
	}
	for name, content := range f.extra {
		entries = append(entries, zipEntry{name: name, content: []byte(content)})
	}
	return zipped(t, f.shape(entries))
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

func zipped(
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
	unpacker bundle.Unpacker,
	home string,
) {
	t.Helper()
	home = t.TempDir()
	return bundle.NewUnpacker(home, fakeSpecs{}, compiler), home
}

func install(
	t *testing.T,
	unpacker bundle.Unpacker,
	version string,
) unpack.Result {
	t.Helper()
	unpacked, err := unpacker.Install(context.Background(), write(t, good(version).build(t)))
	require.NoError(t, err)
	return unpacked
}

func current(
	t *testing.T,
	unpacker bundle.Unpacker,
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

	require.ErrorIs(t, err, archive.ErrRejected)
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

	require.ErrorIs(t, err, archive.ErrRejected)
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

			require.ErrorIs(t, err, archive.ErrRejected)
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
	require.NotErrorIs(t, err, archive.ErrRejected)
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

func TestInstall_ReservedID(t *testing.T) {
	user := func(home string) bundle.Unpacker { return bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}) }
	bundled := func(home string) bundle.Unpacker {
		return bundle.NewBundledUnpacker(home, fakeSpecs{}, &fakeCompiler{})
	}
	tests := []struct {
		name  string
		build func(home string) bundle.Unpacker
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
	require.ErrorAs(t, err, &archive.Rejected{})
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

	require.ErrorIs(t, err, archive.ErrRejected)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
}

func TestUnpacker_Wasm(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "2.0.0")

	got, err := stage.Wasm("demo")
	require.NoError(t, err)
	require.Equal(t, "wasm-2.0.0", string(got))

	_, err = stage.Wasm("absent")
	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestInspectReadsTheIdentityWithoutUnpacking(t *testing.T) {
	data := good("1.2.0").build(t)
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)

	got, err := unpacker.Inspect(t.Context(), write(t, data))

	require.NoError(t, err)
	require.Equal(t, unpack.Result{ID: domain.ExtensionID("demo"), Version: "1.2.0", Digest: sum(data)}, got)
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

func TestReceive(t *testing.T) {
	stage, home := newUnpacker(t, &fakeCompiler{})
	source := write(t, []byte("package bytes"))

	incoming, err := stage.Receive(source)

	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "incoming", filepath.Base(source)), incoming)
	got, err := os.ReadFile(incoming)
	require.NoError(t, err)
	require.Equal(t, []byte("package bytes"), got)
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestReceive_Refusals(t *testing.T) {
	tests := []struct {
		name   string
		source func(t *testing.T) string
		is     error
	}{
		{
			name: "over 32 MiB",
			source: func(t *testing.T) string {
				t.Helper()
				path := filepath.Join(t.TempDir(), "big")
				big, err := os.Create(path)
				require.NoError(t, err)
				require.NoError(t, big.Truncate(32<<20+1))
				require.NoError(t, big.Close())
				return path
			},
			is: archive.ErrRejected,
		},
		{
			name: "missing file",
			source: func(t *testing.T) string {
				t.Helper()
				return filepath.Join(t.TempDir(), "absent")
			},
			is: os.ErrNotExist,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage, home := newUnpacker(t, &fakeCompiler{})

			_, err := stage.Receive(tt.source(t))

			require.ErrorIs(t, err, tt.is)
			require.NoDirExists(t, filepath.Join(home, "incoming"))
		})
	}
}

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

var errEnroll = errors.New("enroll failed")

type fakeEnroller struct {
	err  error
	seen []unpack.Result
}

func (e *fakeEnroller) Enroll(
	_ context.Context,
	unpacked unpack.Result,
) error {
	e.seen = append(e.seen, unpacked)
	return e.err
}

func bundledPackage(
	t *testing.T,
	id string,
	version string,
) []byte {
	t.Helper()
	return fixture{id: id, version: version, wasm: "wasm-"}.build(t)
}

type seedCase struct {
	name     string
	id       string
	empty    bool
	enroll   error
	compile  error
	wantErr  error
	wantAs   any
	enrolled int
}

func TestSeed(t *testing.T) {
	tests := []seedCase{
		{name: "no embedded package does nothing", empty: true},
		{name: "installs the package and enrolls it", id: "git", enrolled: 1},
		{name: "refuses a package with another id", id: "demo", wantAs: &archive.Rejected{}},
		{name: "reports an enroll failure", id: "git", enroll: errEnroll, wantErr: errEnroll, enrolled: 1},
		{name: "reports a compile failure and enrolls nothing", id: "git", compile: os.ErrInvalid, wantAs: &archive.Rejected{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runSeed(t, tt)
		})
	}
}

func runSeed(
	t *testing.T,
	tt seedCase,
) {
	t.Helper()
	var pkg []byte
	if !tt.empty {
		pkg = bundledPackage(t, tt.id, "1.0.0")
	}
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{err: tt.compile})
	enroller := &fakeEnroller{err: tt.enroll}
	err := seed.Seed(context.Background(), home, unpacker, enroller, pkg)
	requireOutcome(t, err, tt.wantErr, tt.wantAs)
	require.Len(t, enroller.seen, tt.enrolled)
	requireNoStaged(t, home)
}

func newBundledUnpacker(
	t *testing.T,
	compiler *fakeCompiler,
) (
	unpacker bundle.Unpacker,
	home string,
) {
	t.Helper()
	home = t.TempDir()
	return bundle.NewBundledUnpacker(home, fakeSpecs{}, compiler), home
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantAs any,
) {
	t.Helper()
	switch {
	case wantErr != nil:
		require.ErrorIs(t, err, wantErr)
	case wantAs != nil:
		require.ErrorAs(t, err, wantAs)
	default:
		require.NoError(t, err)
	}
}

func TestSeed_Versions(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
		want     string
	}{
		{name: "same version twice keeps it", versions: []string{"1.0.0", "1.0.0"}, want: "1.0.0"},
		{name: "a newer binary moves forward", versions: []string{"1.0.0", "1.1.0"}, want: "1.1.0"},
		{name: "an older binary runs its own git", versions: []string{"1.1.0", "1.0.0"}, want: "1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runVersions(t, tt.versions, tt.want)
		})
	}
}

func runVersions(
	t *testing.T,
	versions []string,
	want string,
) {
	t.Helper()
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{})
	enroller := &fakeEnroller{}
	for _, version := range versions {
		pkg := bundledPackage(t, "git", version)
		require.NoError(t, seed.Seed(context.Background(), home, unpacker, enroller, pkg))
	}
	current, err := unpacker.Current("git")
	require.NoError(t, err)
	require.Equal(t, want, current)
	require.Len(t, enroller.seen, len(versions))
	require.Equal(t, want, enroller.seen[len(versions)-1].Version)
}

func requireNoStaged(
	t *testing.T,
	home string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	require.NoError(t, err)
	require.Empty(t, entries)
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

			_, err := unpacker.Install(context.Background(), write(t, zipped(t, tt.entries)))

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

	_, err = unpacker.Install(context.Background(), write(t, buffer.Bytes()))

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
		id   domain.ExtensionID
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

func TestInstalled(t *testing.T) {
	t.Run("missing home", func(t *testing.T) {
		stage := bundle.NewUnpacker(filepath.Join(t.TempDir(), "none"), fakeSpecs{}, &fakeCompiler{})

		ids, err := stage.Installed()

		require.NoError(t, err)
		require.Empty(t, ids)
	})
	t.Run("lists extensions with a current version", func(t *testing.T) {
		stage, home := newUnpacker(t, &fakeCompiler{})
		install(t, stage, "1.0.0")
		require.NoError(t, os.MkdirAll(filepath.Join(home, "stray"), 0o700))
		require.NoError(t, os.MkdirAll(filepath.Join(home, ".unpack-x"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(home, "file"), nil, 0o600))

		ids, err := stage.Installed()

		require.NoError(t, err)
		require.Equal(t, []domain.ExtensionID{"demo"}, ids)
	})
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

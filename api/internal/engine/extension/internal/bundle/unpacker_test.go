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
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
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

func TestInstall_ReservedID(t *testing.T) {
	user := func(home string) bundle.Unpacker { return bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}) }
	bundled := func(home string) bundle.Unpacker {
		return bundle.NewBundledUnpacker(home, fakeSpecs{}, &fakeCompiler{})
	}
	tests := []struct {
		name  string
		build func(home string) bundle.Unpacker
		id    string
		check func(t *testing.T, err error, home, id string)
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

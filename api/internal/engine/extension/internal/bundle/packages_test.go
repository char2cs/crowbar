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
	"testing"

	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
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
			gone: []string{"demo/.unpack-1/x", "demo/.tmp-2"},
			kept: []string{"demo/1.0.0/keep", "incoming/.tmp-3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			seedAll(t, home, tt.gone)
			seedAll(t, home, tt.kept)

			require.NoError(t, bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}, nil).Removal.Recover())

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
	unpacker := bundle.NewUnpacker(filepath.Join(t.TempDir(), "absent"), fakeSpecs{}, &fakeCompiler{}, nil)

	require.NoError(t, unpacker.Removal.Recover())
}

func TestRecover_HomeIsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))

	require.Error(t, bundle.NewUnpacker(path, fakeSpecs{}, &fakeCompiler{}, nil).Removal.Recover())
}

func TestVersions_UpdateRollbackSettle(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, good("1.0.0").build(t))
	require.NoError(t, err)
	_, err = stage.Install(ctx, good("2.0.0").build(t))
	require.NoError(t, err)

	current, err := stage.Catalog.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "2.0.0", current)
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))

	require.NoError(t, stage.Rotation.Rollback("demo"))
	current, err = stage.Catalog.Current("demo")
	require.NoError(t, err)
	require.Equal(t, "1.0.0", current)
	require.NoDirExists(t, filepath.Join(home, "demo", "2.0.0"))
	require.ErrorIs(t, stage.Rotation.Rollback("demo"), fault.ErrNotFound)

	_, err = stage.Install(ctx, good("3.0.0").build(t))
	require.NoError(t, err)
	require.NoError(t, stage.Rotation.Settle("demo"))
	require.NoDirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.DirExists(t, filepath.Join(home, "demo", "3.0.0"))
	require.ErrorIs(t, stage.Rotation.Rollback("demo"), fault.ErrNotFound)
}

func TestVersions_UnknownExtension(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})

	_, err := stage.Catalog.Current("absent")

	require.ErrorIs(t, err, fault.ErrNotFound)
	require.ErrorIs(t, stage.Rotation.Rollback("absent"), fault.ErrNotFound)
	require.ErrorIs(t, stage.Rotation.Settle("absent"), fault.ErrNotFound)
}

func TestVersions_RemoveDeletesEveryVersion(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	_, err := stage.Install(ctx, good("1.0.0").build(t))
	require.NoError(t, err)
	_, err = stage.Install(ctx, good("2.0.0").build(t))
	require.NoError(t, err)

	require.NoError(t, stage.Removal.Remove("demo"))

	require.NoDirExists(t, filepath.Join(home, "demo"))
	_, err = stage.Catalog.Current("demo")
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestVersions_ActivateMovesThePointerAndKeepsThePrevious(t *testing.T) {
	ctx := context.Background()
	stage, home := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	_, err := stage.Stage(ctx, write(t, good("2.0.0").build(t)))
	require.NoError(t, err)

	require.NoError(t, stage.Rotation.Activate("demo", "2.0.0"))

	require.Equal(t, "2.0.0", current(t, stage))
	require.DirExists(t, filepath.Join(home, "demo", "1.0.0"))
	require.NoError(t, stage.Rotation.Rollback("demo"))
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

			require.NoError(t, stage.Removal.Discard("demo", tt.version))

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
			got, err := stage.Reader.File("demo", tt.file)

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
		{name: "missing file", id: "demo", file: "tools/none.schema.json", want: fault.ErrNotFound},
		{name: "parent segment", id: "demo", file: "../x", want: fault.ErrInvalid},
		{name: "absolute", id: "demo", file: "/etc/passwd", want: fault.ErrInvalid},
		{name: "unknown extension", id: "absent", file: indexFile, want: fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := stage.Reader.File(tt.id, tt.file)

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")

	got, err := stage.Reader.Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), `"ID":"demo"`)
	_, err = stage.Reader.Manifest("absent")
	require.ErrorIs(t, err, fault.ErrNotFound)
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
		{"refuses a path that climbs out", "2.0.0", "../x", "", fault.ErrInvalid},
		{"reports a missing file", "2.0.0", "absent", "", fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.Catalog.Pinned(tt.version).File("demo", tt.file)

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

	got, err := stage.Catalog.Pinned("2.0.0").Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), "2.0.0")
}

func serving(
	t *testing.T,
	versions ...fixture,
) serve.Files {
	t.Helper()
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	for _, held := range versions {
		install(t, unpacker, held.version)
	}
	return serve.New(home, fakeSpecs{})
}

func readAll(
	t *testing.T,
	server serve.Files,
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
		{name: "traversal", rel: "../extension.wasm", wantErr: fault.ErrInvalid},
		{name: "deep traversal", rel: "assets/../../extension.wasm", wantErr: fault.ErrInvalid},
		{name: "absolute", rel: "/index.html", wantErr: fault.ErrInvalid},
		{name: "backslash", rel: `assets\app.js`, wantErr: fault.ErrInvalid},
		{name: "empty", rel: "", wantErr: fault.ErrInvalid},
		{name: "dot", rel: ".", wantErr: fault.ErrInvalid},
		{name: "missing", rel: "nope.html", wantErr: fault.ErrNotFound},
		{name: "directory", rel: "assets", wantErr: fault.ErrNotFound},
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

	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestServer_OpenServesTheCurrentVersion(t *testing.T) {
	server := serving(t, good("1.0.0"), good("2.0.0"))

	require.Equal(t, "<html>2.0.0</html>", readAll(t, server, "index.html"))
}

func TestServer_OpenPackageWithoutUI(t *testing.T) {
	headless := good("1.0.0")
	headless.headless = true
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	_, err := unpacker.Install(t.Context(), headless.build(t))
	require.NoError(t, err)
	server := serve.New(home, fakeSpecs{})

	_, openErr := server.Open("demo", "index.html")
	digest, digestErr := server.UIDigest("demo")

	require.ErrorIs(t, openErr, fault.ErrNotFound)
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

	require.ErrorIs(t, err, fault.ErrNotFound)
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
	err      error
	closeErr error
	dies     bool
	seen     [][]byte
	closed   int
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
	if c.err != nil {
		return nil, c.err
	}
	return compiledModule{compiler: c}, nil
}

type compiledModule struct {
	loader.Module
	compiler *fakeCompiler
}

func (m compiledModule) Close(
	_ context.Context,
) error {
	m.compiler.closed++
	return m.compiler.closeErr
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
	return bundle.NewUnpacker(home, fakeSpecs{}, compiler, domainbundle.Bundle{{ID: "git"}}), home
}

func install(
	t *testing.T,
	unpacker bundle.Unpacker,
	version string,
) unpack.Result {
	t.Helper()
	unpacked, err := unpacker.Install(context.Background(), good(version).build(t))
	require.NoError(t, err)
	return unpacked
}

func current(
	t *testing.T,
	unpacker bundle.Unpacker,
) string {
	t.Helper()
	version, err := unpacker.Catalog.Current("demo")
	require.NoError(t, err)
	return version
}

func TestInstall_WhoMayHaveAnID(t *testing.T) {
	carried := domainbundle.Bundle{{ID: "git"}, {ID: "lantern"}}
	user := func(home string) bundle.Unpacker {
		return bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}, carried)
	}
	listed := func(home string) bundle.Unpacker {
		return bundle.NewBundledUnpacker(home, fakeSpecs{}, &fakeCompiler{}, "git")
	}
	tests := []struct {
		name  string
		build func(home string) bundle.Unpacker
		id    string
		check func(t *testing.T, err error, home, id string)
	}{
		{name: "a user package with the id of one that comes with Crowbar is refused", build: user, id: "git", check: requireRefused},
		{name: "so is one with the id of another", build: user, id: "lantern", check: requireRefused},
		{name: "a user package with another id installs", build: user, id: "demo", check: requireAdmitted},
		{name: "the listed package installs", build: listed, id: "git", check: requireAdmitted},
		{name: "a package listed under another id is refused", build: listed, id: "demo", check: requireRefused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			pkg := fixture{id: tt.id, version: "1.0.0", wasm: "wasm-"}.build(t)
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
	_ domainbundle.Entry,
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
	enroll   error
	compile  error
	wantErr  error
	wantAs   any
	enrolled int
}

func TestSeed(t *testing.T) {
	tests := []seedCase{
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
	member := domainbundle.Entry{ID: "git", Package: bundledPackage(t, tt.id, "1.0.0")}
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{err: tt.compile})
	enroller := &fakeEnroller{err: tt.enroll}
	err := seed.Seed(context.Background(), unpacker, enroller, member)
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
	return bundle.NewBundledUnpacker(home, fakeSpecs{}, compiler, "git"), home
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

func TestBundledInstall_LeavesWhatIsCurrentToItsCaller(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
	}{
		{name: "a first package", versions: []string{"1.0.0"}},
		{name: "a newer one beside what is current", versions: []string{"1.0.0", "1.1.0"}},
		{name: "an older one beside what is current", versions: []string{"1.1.0", "1.0.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, home := newBundledUnpacker(t, &fakeCompiler{})
			last := len(tt.versions) - 1
			makeCurrent(t, unpacker, tt.versions[:last])
			before, beforeErr := unpacker.Catalog.Current("git")

			unpacked, err := unpacker.Install(t.Context(), bundledPackage(t, "git", tt.versions[last]))

			require.NoError(t, err)
			require.DirExists(t, filepath.Join(home, "git", unpacked.Version))
			after, afterErr := unpacker.Catalog.Current("git")
			require.Equal(t, before, after)
			require.Equal(t, beforeErr, afterErr)
		})
	}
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

func TestInstall_ClosesWhatItCompiled(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, _ := newUnpacker(t, compiler)

	_, err := unpacker.Install(context.Background(), good("1.0.0").build(t))

	require.NoError(t, err)
	require.Equal(t, len(compiler.seen), compiler.closed)
}

func TestInstall_ReportsAFailedClose(t *testing.T) {
	failure := errors.New("close")
	unpacker, _ := newUnpacker(t, &fakeCompiler{closeErr: failure})

	_, err := unpacker.Install(context.Background(), good("1.0.0").build(t))

	require.ErrorIs(t, err, failure)
}

func makeCurrent(
	t *testing.T,
	unpacker bundle.Unpacker,
	versions []string,
) {
	t.Helper()
	for _, version := range versions {
		_, err := unpacker.Install(t.Context(), bundledPackage(t, "git", version))
		require.NoError(t, err)
		require.NoError(t, unpacker.Rotation.Activate("git", version))
	}
}

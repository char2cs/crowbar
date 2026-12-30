package local_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"

	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	oversizedPackage  = 33 << 20
	queuedPackageName = "demo-1.0.0.crowbar-ext"
	queuedRequestName = "uninstall-demo.json"
	wasmName          = "extension.wasm"
	manifestTemplate  = `manifest: 1
id: demo
name: Demo
version: 1.0.0
author: Tester
description: A demo extension.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
ui: ui/
files:
%s
storage-version: 1
grants:
  - net: [example.org]
contributes:
  decorations: [row.badges]
  slots: [new-thread.footer]
  sidebars: [{ id: side, title: Side, icon: sidebar, entry: "ui/index.html#side" }]
events:
  emit: [demo.changed]
schedule:
  - { id: poll, every: 1m, while: space-open }
`
)

type fileKind int

const (
	goodPackage fileKind = iota
	notAPackage
	overTheLimit
	missingFile
)

func newLocal(
	home string,
) local.Local {
	return local.New(home, filepath.Join(home, "extension.db"), nil)
}

func queuedNames(
	t *testing.T,
	home string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func writeFile(
	t *testing.T,
	path string,
	content []byte,
) string {
	t.Helper()
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func packageOf(
	t *testing.T,
) string {
	t.Helper()
	files := map[string][]byte{
		wasmName:                     []byte("wasm-1.0.0"),
		"ui/index.html":              []byte("<html></html>"),
		"events/changed.schema.json": []byte(`{"type":"object"}`),
	}
	var listed []string
	for name, content := range files {
		digest := sha256.Sum256(content)
		listed = append(listed, "  "+name+": "+hex.EncodeToString(digest[:]))
	}
	files["crowbar.extension.yaml"] = []byte(fmt.Sprintf(manifestTemplate, strings.Join(listed, "\n")))
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return writeFile(t, filepath.Join(t.TempDir(), queuedPackageName), buffer.Bytes())
}

func (k fileKind) path(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	switch k {
	case goodPackage:
		return packageOf(t)
	case notAPackage:
		return writeFile(t, filepath.Join(dir, "broken.crowbar-ext"), []byte("nope"))
	case overTheLimit:
		path := writeFile(t, filepath.Join(dir, "big.crowbar-ext"), nil)
		require.NoError(t, os.Truncate(path, oversizedPackage))
		return path
	case missingFile:
		return filepath.Join(dir, "gone.crowbar-ext")
	}
	return ""
}

type queueCase struct {
	name       string
	kind       fileKind
	want       local.Queued
	wantQueued []string
	wantExit   int
}

func TestQueue(t *testing.T) {
	tests := []queueCase{
		{name: "a good package is queued under its own name", kind: goodPackage, want: local.Queued{ID: "demo", Version: "1.0.0"}, wantQueued: []string{queuedPackageName}},
		{name: "a file that is not a package is refused", kind: notAPackage, wantExit: 10},
		{name: "a package over the limit is refused before any copy", kind: overTheLimit, wantExit: 10},
		{name: "a missing file fails", kind: missingFile, wantExit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c queueCase) check(t *testing.T) {
	home := t.TempDir()

	got, err := newLocal(home).Queue(t.Context(), c.kind.path(t))

	require.Equal(t, c.want, got)
	require.Equal(t, c.wantQueued, queuedNames(t, home))
	if c.wantExit == 0 {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	require.Equal(t, c.wantExit, registry.ExitOf(err.Error()))
}

func TestRequestUninstall(t *testing.T) {
	home := t.TempDir()

	err := newLocal(home).RequestUninstall("demo", "1.0.0", "abc")

	require.NoError(t, err)
	require.Equal(t, []string{queuedRequestName}, queuedNames(t, home))
}

type authorCase struct {
	name      string
	installed bool
	want      string
}

type noCompiler struct{}

func (noCompiler) Compile(
	_ context.Context,
	_ []byte,
) (
	loader.Module,
	error,
) {
	return idleModule{}, nil
}

type idleModule struct{ loader.Module }

func (idleModule) Close(
	_ context.Context,
) error {
	return nil
}

func TestAuthor(t *testing.T) {
	tests := []authorCase{
		{name: "the installed manifest names its author", installed: true, want: "Tester"},
		{name: "nothing installed has no author"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	home := t.TempDir()
	if c.installed {
		unpacker := bundle.NewUnpacker(home, declaration.Decoder(registry.Decode), noCompiler{}, nil)
		pkg, err := os.ReadFile(packageOf(t))
		require.NoError(t, err)
		_, err = unpacker.Install(t.Context(), pkg)
		require.NoError(t, err)
	}

	got, err := newLocal(home).Author("demo")

	require.NoError(t, err)
	require.Equal(t, c.want, got)
}

func queue(
	t *testing.T,
	home string,
	name string,
	content []byte,
) (
	path string,
) {
	t.Helper()
	dir := filepath.Join(home, "incoming")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	return writeFile(t, filepath.Join(dir, name), content)
}

func TestLocalPending_DescribesEachQueuedFile(t *testing.T) {
	home := t.TempDir()
	raw, err := os.ReadFile(packageOf(t))
	require.NoError(t, err)
	sum := sha256.Sum256(raw)
	queue(t, home, queuedPackageName, raw)
	queue(t, home, queuedRequestName, []byte(`{"id":"demo","version":"1.0.0","digest":"abc"}`))
	queue(t, home, "broken.crowbar-ext", []byte("nope"))
	queue(t, home, "uninstall-bad.json", []byte("nope"))
	queue(t, home, "uninstall-id.json", []byte(`{"id":"Bad_Id"}`))

	entries, err := newLocal(home).Pending(t.Context())

	require.NoError(t, err)
	byName := map[string]local.Entry{}
	for _, entry := range entries {
		byName[filepath.Base(entry.Path)] = entry
	}
	require.Len(t, byName, 5)
	pkg := byName[queuedPackageName]
	assert.Equal(t, local.QueuedPackage, pkg.Kind)
	assert.EqualValues(t, "demo", pkg.ID)
	assert.Equal(t, "1.0.0", pkg.Release.Version.String())
	assert.Equal(t, hex.EncodeToString(sum[:]), pkg.Release.Digest)
	require.NoError(t, pkg.Invalid)
	request := byName[queuedRequestName]
	assert.Equal(t, local.QueuedUninstall, request.Kind)
	assert.EqualValues(t, "demo", request.ID)
	assert.Equal(t, "abc", request.Release.Digest)
	require.NoError(t, request.Invalid)
	require.Error(t, byName["broken.crowbar-ext"].Invalid)
	require.Error(t, byName["uninstall-bad.json"].Invalid)
	require.Error(t, byName["uninstall-id.json"].Invalid)
}

func TestLocalPending_OfAnEmptyQueue(t *testing.T) {
	entries, err := newLocal(t.TempDir()).Pending(t.Context())

	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestLocalPending_RefusesACancelledContext(t *testing.T) {
	home := t.TempDir()
	queue(t, home, "a.crowbar-ext", []byte("x"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := newLocal(home).Pending(ctx)

	require.ErrorIs(t, err, context.Canceled)
}

func TestLocalSettlesQueuedFiles(t *testing.T) {
	home := t.TempDir()
	discarded := queue(t, home, "a.crowbar-ext", []byte("x"))
	quarantined := queue(t, home, "b.crowbar-ext", []byte("x"))
	held := newLocal(home)

	require.NoError(t, held.Discard(discarded))
	require.NoError(t, held.Quarantine(quarantined))

	assert.NoFileExists(t, discarded)
	assert.NoFileExists(t, quarantined)
	assert.FileExists(t, filepath.Join(home, "incoming", "failed", "b.crowbar-ext"))
}

func TestLocalFolder_IsWhereQueuedFilesArrive(t *testing.T) {
	home := t.TempDir()
	held := newLocal(home)

	dir, err := held.Folder()

	require.NoError(t, err)
	assert.Equal(t, filepath.Dir(queue(t, home, queuedPackageName, []byte("x"))), dir)
}

func TestLocalFolder_FailsWhereItCannotExist(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(home, []byte("x"), 0o600))

	_, err := newLocal(home).Folder()

	require.Error(t, err)
}

func seedDatabase(
	t *testing.T,
	path string,
	table string,
	records ...registry.Record,
) {
	t.Helper()
	db, err := sql.Open(glebarez.DriverName, path)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE "+table+" (key TEXT PRIMARY KEY, body BLOB)")
	require.NoError(t, err)
	for _, held := range records {
		body, err := json.Marshal(held)
		require.NoError(t, err)
		_, err = db.ExecContext(t.Context(), "INSERT INTO "+table+" (key, body) VALUES (?, ?)", held.ID.String(), body)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
}

func dirNames(
	t *testing.T,
	dir string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

type recordsCase struct {
	name    string
	table   string
	garbage bool
	seeded  []registry.Record
	want    []registry.Record
	fails   bool
}

func TestRecords(t *testing.T) {
	enabled := registry.Record{ID: "quill", Desired: "enabled", State: "idle", Current: registry.Release{Version: "1.2.0", Digest: "d1"}}
	disabled := registry.Record{ID: "demo", Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0", Digest: "d2"}}
	broken := registry.Record{ID: "broken", Desired: "disabled", State: "queue-failed", Reason: "bad"}
	tests := []recordsCase{
		{name: "no database yet"},
		{name: "a database without the records table", table: "other"},
		{name: "every record the engine keeps", table: "registry_records", seeded: []registry.Record{enabled, disabled}, want: []registry.Record{disabled, enabled}},
		{name: "what came with Crowbar first, then install order", table: "registry_records", seeded: placed("c", "a", "git", "b"), want: placed("git", "c", "a", "b")},
		{name: "installed records without a sequence before a queue failure", table: "registry_records", seeded: []registry.Record{broken, enabled, disabled}, want: []registry.Record{disabled, enabled, broken}},
		{name: "a file that is not a database", garbage: true, fails: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func placed(
	ids ...extension.ID,
) (
	records []registry.Record,
) {
	sequences := map[extension.ID]int{"c": 1, "a": 2, "git": 3, "b": 4}
	for _, id := range ids {
		records = append(records, registry.Record{ID: id, Sequence: sequences[id], Bundled: id == "git"})
	}
	return records
}

func (c recordsCase) check(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	if c.table != "" {
		seedDatabase(t, path, c.table, c.seeded...)
	}
	if c.garbage {
		require.NoError(t, os.WriteFile(path, []byte("not sqlite at all, not even close"), 0o600))
	}

	got, err := newLocal(home).Records(t.Context())

	require.Equal(t, c.fails, err != nil)
	require.Equal(t, c.want, got)
}

func TestRecords_LeavesTheDatabaseUntouched(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	seedDatabase(t, path, "registry_records", registry.Record{ID: "demo"})
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	_, err = newLocal(home).Records(t.Context())

	require.NoError(t, err)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.Equal(t, []string{"extension.db"}, dirNames(t, home))
}

func TestQueue_RefusesTheIDOfOneThatComesWithCrowbar(t *testing.T) {
	tests := []struct {
		name    string
		carried domainbundle.Bundle
		refused bool
	}{
		{name: "carried by this build", carried: domainbundle.Bundle{{ID: "demo"}}, refused: true},
		{name: "not carried", carried: domainbundle.Bundle{{ID: "git"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			opened := local.New(home, filepath.Join(home, "extension.db"), tt.carried)

			_, err := opened.Queue(t.Context(), goodPackage.path(t))

			require.Equal(t, tt.refused, err != nil, err)
		})
	}
}

type toldCase struct {
	name    string
	carried domainbundle.Bundle
	record  registry.Record
	bundled bool
}

func TestRecords_AreToldByWhatThisBuildCarries(t *testing.T) {
	carried := domainbundle.Bundle{{ID: "git", OnAtStart: true}, {ID: "lantern"}}
	tests := []toldCase{
		{name: "one on from the start, before the engine ever marked it", carried: carried, record: registry.Record{ID: "git"}, bundled: true},
		{name: "somebody's own under the id of one that is off", carried: carried, record: registry.Record{ID: "lantern"}},
		{name: "one that is off and marked", carried: carried, record: registry.Record{ID: "lantern", Bundled: true}, bundled: true},
		{name: "one no longer carried", carried: carried, record: registry.Record{ID: "gone", Bundled: true}},
		{name: "a build without a list keeps what is written", record: registry.Record{ID: "gone", Bundled: true}, bundled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt toldCase) run(
	t *testing.T,
) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	seedDatabase(t, path, "registry_records", tt.record)

	got, err := local.New(home, path, tt.carried).Records(t.Context())

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, tt.bundled, got[0].Bundled)
}

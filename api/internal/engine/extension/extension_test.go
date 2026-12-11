package extension_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	demoID       = domain.ExtensionID("demo")
	demoVersion  = "1.0.0"
	demoWasmName = "extension.wasm"
	spaceOne     = "space-1"
	spaceTwo     = "space-2"
	demoManifest = `manifest: 1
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

type memory[T any, K comparable] struct {
	mu    sync.Mutex
	items map[K]T
	key   func(T) K
}

func newMemory[T any, K comparable](
	key func(T) K,
) *memory[T, K] {
	return &memory[T, K]{items: map[K]T{}, key: key}
}

func (m *memory[T, K]) FindByKey(
	_ context.Context,
	id K,
) (
	*T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, found := m.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (m *memory[T, K]) Save(
	_ context.Context,
	item T,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[m.key(item)] = item
	return nil
}

func (m *memory[T, K]) Delete(
	_ context.Context,
	id K,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memory[T, K]) Atomically(
	_ context.Context,
	fn func(tx port.StoreTx[T, K]) error,
) error {
	return fn(memoryTx[T, K]{m})
}

type memoryTx[T any, K comparable] struct {
	*memory[T, K]
}

func (memoryTx[T, K]) Native() any { return nil }

type revisionTx struct {
	db *gorm.DB
}

func (t revisionTx) FindByKey(
	ctx context.Context,
	spaceID string,
) (
	*extension.RevisionRecord,
	error,
) {
	var records []extension.RevisionRecord
	err := t.db.WithContext(ctx).Where("space = ?", spaceID).Limit(1).Find(&records).Error
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func (t revisionTx) Save(
	ctx context.Context,
	record extension.RevisionRecord,
) error {
	return t.db.WithContext(ctx).Save(&record).Error
}

func (t revisionTx) Delete(
	ctx context.Context,
	spaceID string,
) error {
	return t.db.WithContext(ctx).Delete(&extension.RevisionRecord{}, "space = ?", spaceID).Error
}

func (t revisionTx) Native() any { return t.db }

type gormTransactions struct {
	db *gorm.DB
}

func (g gormTransactions) Atomically(
	ctx context.Context,
	fn func(tx port.StoreTx[extension.RevisionRecord, string]) error,
) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(revisionTx{db: tx})
	})
}

type guestCall struct {
	export string
	args   []any
}

type guest struct {
	mu         sync.Mutex
	calls      []guestCall
	opened     int
	compiles   int
	compileErr error
	hosts      []runtime.Host
	during     func()
	outcome    runtime.ToolOutcome
	migrated   runtime.Result[runtime.Unit, string]
}

func (g *guest) record(
	export string,
	args []any,
) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls = append(g.calls, guestCall{export: export, args: args})
}

func (g *guest) called(
	export string,
) (
	matching []guestCall,
) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, held := range g.calls {
		if held.export == export {
			matching = append(matching, held)
		}
	}
	return matching
}

func (g *guest) instances() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.opened
}

type guestInstance struct {
	guest *guest
}

func (i guestInstance) Call(
	_ context.Context,
	export string,
	args ...any,
) (
	[]any,
	error,
) {
	i.guest.record(export, args)
	if i.guest.during != nil {
		i.guest.during()
	}
	switch export {
	case "action":
		return []any{runtime.Result[runtime.ActionResult, runtime.Error]{Ok: runtime.ActionResult{Value: "done"}}}, nil
	case "mcp-call":
		return []any{runtime.Result[runtime.ToolOutcome, runtime.Error]{Ok: i.guest.outcome}}, nil
	case "on-event":
		return []any{runtime.Result[runtime.Unit, runtime.Error]{}}, nil
	case "slot":
		return []any{[][]runtime.SlotItem{{}}}, nil
	case "serve":
		return []any{runtime.Result[string, runtime.Error]{Ok: "{}"}}, nil
	case "migrate":
		return []any{i.guest.migrated}, nil
	}
	return nil, nil
}

func (guestInstance) Usage() runtime.Usage {
	return runtime.Usage{Held: true, Memory: 4096}
}

func (guestInstance) Close(
	_ context.Context,
) error {
	return nil
}

type fakeWasm struct {
	guest   *guest
	entries int
}

func (f fakeWasm) Compile(
	_ context.Context,
	_ []byte,
) (
	runtime.Module,
	error,
) {
	f.guest.mu.Lock()
	defer f.guest.mu.Unlock()
	f.guest.compiles++
	return nil, f.guest.compileErr
}

func (f fakeWasm) Instantiate(
	_ context.Context,
	_ runtime.Module,
	imports runtime.Host,
) (
	runtime.Instance,
	error,
) {
	f.guest.mu.Lock()
	defer f.guest.mu.Unlock()
	f.guest.opened++
	f.guest.hosts = append(f.guest.hosts, imports)
	return guestInstance{guest: f.guest}, nil
}

func (f fakeWasm) CacheEntries() (
	int,
	error,
) {
	return f.entries, nil
}

type openSpaces struct {
	spaces []space.Space
}

func (o openSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	for _, held := range o.spaces {
		if held.ID == id {
			return held, nil
		}
	}
	return space.Space{}, nil
}

func (o openSpaces) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return o.spaces, nil
}

type ignoreCall struct {
	space string
	key   extension.FolderKey
}

type recordingIgnore struct {
	mu    sync.Mutex
	calls []ignoreCall
}

func (r *recordingIgnore) SetIgnorePatterns(
	_ context.Context,
	_ domain.ExtensionID,
	spaceID string,
	key extension.FolderKey,
	_ []string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, ignoreCall{space: spaceID, key: key})
	return nil
}

type ownedFolders struct {
	folders []folder.Folder
}

func (o ownedFolders) List(
	_ context.Context,
	_ domain.ExtensionID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	if spaceID != spaceOne {
		return nil, nil
	}
	return o.folders, nil
}

type memoryKeychain struct {
	mu     sync.Mutex
	values map[string]string
}

func (k *memoryKeychain) Get(
	key string,
) (
	string,
	error,
) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.values[key], nil
}

func (k *memoryKeychain) Set(
	key string,
	value string,
) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.values[key] = value
	return nil
}

func (k *memoryKeychain) Delete(
	key string,
) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.values, key)
	return nil
}

type unusedAllocations struct{}

func (unusedAllocations) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ string,
) (
	bool,
	error,
) {
	return false, nil
}

type unusedPaths struct{}

func (unusedPaths) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type storageUsage struct{}

func (storageUsage) Used(
	_ context.Context,
	_ domain.ExtensionID,
) (
	uint64,
	error,
) {
	return 0, nil
}

type rig struct {
	ext     *extension.Extension
	reg     *registry.Registry
	guest   *guest
	ignore  *recordingIgnore
	finish  *operationFinisher
	state   *os.Root
	records *memory[registry.Record, domain.ExtensionID]
	home    string
}

func newRig(
	t *testing.T,
) *rig {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, decoration.Migrate(db))
	home := t.TempDir()
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, state.Close()) })
	logger := slog.New(slog.DiscardHandler)
	engine, err := broker.New(nil, broker.DefaultLimits(), t.TempDir(), t.TempDir(), http.DefaultClient, &memoryKeychain{values: map[string]string{}}, logger)
	require.NoError(t, err)
	records := newMemory(func(item registry.Record) domain.ExtensionID { return item.ID })
	books := newMemory(func(item registry.Book) domain.ExtensionID { return item.Extension })
	spaces := openSpaces{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}, {ID: spaceTwo, Root: "/spaces/two"}}}
	ignore := &recordingIgnore{}
	finisher := &operationFinisher{failed: map[string]string{}}
	taken := &guest{outcome: runtime.ToolOutcomeDone{Value: runtime.ToolResult{Text: "ok"}}}
	reg := registry.New(records, books, emitter{})
	ext := extension.New(t.Context(), extension.Ports{
		Registry: reg,
		Wasm:     fakeWasm{guest: taken, entries: 3},
		Broker:   engine,
		Logger:   logger,
		Home:     home,
		State:    state,
		Folders: extension.FolderPorts{
			Lister:      ownedFolders{folders: []folder.Folder{{OwnerKey: "worktree-a"}}},
			Writer:      folderWriter{},
			Ignore:      ignore,
			Icons:       iconStore{},
			Allocator:   pathAllocator{},
			Allocations: unusedAllocations{},
			Allocated:   unusedPaths{},
		},
		Threads: extension.ThreadPorts{
			Reader:  threadReader{},
			Creator: threadCreator{},
			Poster:  threadPoster{},
			Mover:   threadMover{},
			Deleter: threadDeleter{},
		},
		Operations: extension.OperationPorts{
			Starter:  operationStarter{},
			Lease:    operationLease{},
			Cancel:   operationCancel{},
			Finisher: finisher,
		},
		Storage: extension.StoragePorts{
			Entries: entryReader{},
			Writes:  entryWriter{},
			Batches: batchWriter{},
			Blobs:   blobReader{},
			Puts:    blobWriter{},
			Usage:   storageUsage{},
		},
		Stores: extension.Stores{
			Idempotency: newMemory(func(item extension.IdempotencyRecord) string { return item.Key }),
			Migration:   newMemory(func(item extension.MigrationRecord) string { return item.Extension }),
			Constraints: newMemory(func(item extension.ConstraintRecord) string { return item.Extension }),
			Revisions:   gormTransactions{db: db},
		},
		Spaces:   spaces,
		Settings: settingReader{},
		Emitter:  emitter{},
	})
	t.Cleanup(func() { require.NoError(t, ext.Shutdown(context.Background())) })
	return &rig{ext: ext, reg: reg, guest: taken, ignore: ignore, finish: finisher, state: state, records: records, home: home}
}

func demoFiles() map[string][]byte {
	return releaseFiles(demoVersion, identity)
}

func identity(
	manifest string,
) string {
	return manifest
}

func releaseFiles(
	version string,
	edit func(manifest string) string,
) (
	files map[string][]byte,
) {
	files = map[string][]byte{
		demoWasmName:                 []byte("wasm-" + version),
		"ui/index.html":              []byte("<html></html>"),
		"events/changed.schema.json": []byte(`{"type":"object"}`),
	}
	var listed []string
	for name, content := range files {
		digest := sha256.Sum256(content)
		listed = append(listed, "  "+name+": "+hex.EncodeToString(digest[:]))
	}
	manifest := fmt.Sprintf(demoManifest, strings.Join(listed, "\n"))
	manifest = strings.Replace(manifest, "\nversion: "+demoVersion+"\n", "\nversion: "+version+"\n", 1)
	files["crowbar.extension.yaml"] = []byte(edit(manifest))
	return files
}

func packageOf(
	t *testing.T,
) string {
	t.Helper()
	return packageAt(t, demoVersion, identity)
}

func packageAt(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) (
	path string,
) {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range releaseFiles(version, edit) {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	path = filepath.Join(t.TempDir(), "demo-"+version+".crowbar-ext")
	require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o600))
	return path
}

func (r *rig) recordExits(
	t *testing.T,
	exits string,
) {
	t.Helper()
	if exits == "" {
		return
	}
	require.NoError(t, r.state.WriteFile(containment.ExitsFile, []byte(exits), 0o600))
}

func (r *rig) callTimes(
	t *testing.T,
	count int,
) (
	err error,
) {
	t.Helper()
	for range count {
		_, err = r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
	}
	return err
}

func (r *rig) install(
	t *testing.T,
) {
	t.Helper()
	_, err := r.ext.Install(context.Background(), packageOf(t))
	require.NoError(t, err)
}

func (r *rig) turnOn(
	t *testing.T,
) {
	t.Helper()
	r.install(t)
	require.NoError(t, r.ext.Enable(context.Background(), demoID))
}

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"starts with nothing installed", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.Empty(t, r.ext.Catalogue().Interfaces)
		}},
		{"shuts down once", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.NoError(t, r.ext.Shutdown(context.Background()))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

const (
	moduleInternal = "github.com/char2cs/crowbar/api/internal/"
	rootImport     = moduleInternal + "engine/extension"
)

func importsOf(
	t *testing.T,
	dir string,
) (
	imports []string,
) {
	t.Helper()
	pkg, err := build.ImportDir(dir, 0)
	var empty *build.NoGoError
	if errors.As(err, &empty) {
		return nil
	}
	require.NoError(t, err)
	return slices.Concat(pkg.Imports, pkg.TestImports, pkg.XTestImports)
}

func TestRoot_ImportsOnlyItsStagesItsPortAndItsSubEngineRoots(t *testing.T) {
	allowed := []string{
		moduleInternal + "domain",
		rootImport + "/internal/",
		rootImport + "/port",
		rootImport + "/registry",
		rootImport + "/runtime",
		rootImport + "/broker",
	}
	pkg, err := build.ImportDir(".", 0)
	require.NoError(t, err)
	var offenders []string
	for _, imported := range pkg.Imports {
		inModule := strings.HasPrefix(imported, moduleInternal)
		permitted := slices.ContainsFunc(allowed, func(prefix string) bool {
			return strings.HasPrefix(imported, prefix)
		})
		if inModule && !permitted {
			offenders = append(offenders, imported)
		}
	}

	require.Empty(t, offenders)
}

func TestStages_NeverImportTheRoot(t *testing.T) {
	var offenders []string
	for _, tree := range []string{"internal", "port", "registry", "runtime", "broker"} {
		offenders = append(offenders, rootImporters(t, tree)...)
	}

	require.Empty(t, offenders)
}

func rootImporters(
	t *testing.T,
	tree string,
) (
	offenders []string,
) {
	t.Helper()
	walk := func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		if slices.Contains(importsOf(t, path), rootImport) {
			offenders = append(offenders, path)
		}
		return nil
	}
	require.NoError(t, filepath.WalkDir(tree, walk))
	return offenders
}

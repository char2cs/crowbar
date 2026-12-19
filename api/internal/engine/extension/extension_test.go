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
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	extensionstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	runguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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

func (m *memory[T, K]) FindAll(
	_ context.Context,
) (
	[]T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Collect(maps.Values(m.items)), nil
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
	fn func(tx extensionstore.Tx[T, K]) error,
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

func (t revisionTx) FindAll(
	ctx context.Context,
) (
	records []extension.RevisionRecord,
	err error,
) {
	err = t.db.WithContext(ctx).Find(&records).Error
	return records, err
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
	fn func(tx extensionstore.Tx[extension.RevisionRecord, string]) error,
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
	hosts      []wit.Imports
	during     func()
	within     func(ctx context.Context)
	outcome    wittypes.ToolOutcome
	migrated   witabi.Result[witabi.Unit, string]
	failure    error
	items      []wittypes.SlotItem
	value      string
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

func (g *guest) answer() string {
	if g.value == "" {
		return "done"
	}
	return g.value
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
	ctx context.Context,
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
	if i.guest.within != nil {
		i.guest.within(ctx)
	}
	switch export {
	case "action":
		if i.guest.failure != nil {
			return nil, i.guest.failure
		}
		return []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{Ok: wittypes.ActionResult{Value: i.guest.answer()}}}, nil
	case "mcp-call":
		return []any{witabi.Result[wittypes.ToolOutcome, wittypes.Error]{Ok: i.guest.outcome}}, nil
	case "on-event":
		return []any{witabi.Result[witabi.Unit, wittypes.Error]{}}, nil
	case "slot":
		return []any{[][]wittypes.SlotItem{i.guest.items}}, nil
	case "serve":
		return []any{witabi.Result[string, wittypes.Error]{Ok: "{}"}}, nil
	case "migrate":
		return []any{i.guest.migrated}, nil
	}
	return nil, nil
}

func (guestInstance) Usage() runguest.Usage {
	return runguest.Usage{Held: true, Memory: 4096}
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
	loader.Module,
	error,
) {
	f.guest.mu.Lock()
	defer f.guest.mu.Unlock()
	f.guest.compiles++
	return nil, f.guest.compileErr
}

func (f fakeWasm) Instantiate(
	_ context.Context,
	_ loader.Module,
	imports wit.Imports,
) (
	runguest.Instance,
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
	ports   extension.Ports
	clock   *fakeClock
	ext     *extension.Extension
	broker  *broker.Broker
	reg     *registry.Registry
	guest   *guest
	ignore  *recordingIgnore
	finish  *operationFinisher
	state   *os.Root
	records *memory[registry.Record, domain.ExtensionID]
	books   *memory[registry.Book, domain.ExtensionID]
	rules   *memory[extension.ConstraintRecord, string]
	home    string
	emits   *txEmitter
}

func newRig(
	t *testing.T,
) (
	r *rig,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, decoration.Migrate(db))
	home := t.TempDir()
	emits := &txEmitter{}
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, state.Close()) })
	logger := slog.New(slog.DiscardHandler)
	clock := newFakeClock()
	engine, err := broker.New([]string{"PATH=" + os.Getenv("PATH")}, broker.DefaultLimits(), clock, t.TempDir(), t.TempDir(), http.DefaultClient, &memoryKeychain{values: map[string]string{}}, logger)
	require.NoError(t, err)
	records := newMemory(func(item registry.Record) domain.ExtensionID { return item.ID })
	rules := newMemory(func(item extension.ConstraintRecord) string { return item.Extension })
	books := newMemory(func(item registry.Book) domain.ExtensionID { return item.Extension })
	spaces := openSpaces{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}, {ID: spaceTwo, Root: "/spaces/two"}}}
	ignore := &recordingIgnore{}
	finisher := &operationFinisher{failed: map[string]string{}}
	taken := &guest{outcome: wittypes.ToolOutcomeDone{Value: wittypes.ToolResult{Text: "ok"}}}
	reg := registry.New(records, books, emitter{})
	ports := extension.Ports{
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
			Constraints: rules,
			Revisions:   gormTransactions{db: db},
		},
		Spaces:   spaces,
		Settings: settingReader{},
		Emitter:  emits,
		Signals:  signaler{},
	}
	r = &rig{ports: ports, clock: clock, broker: engine, reg: reg, guest: taken, ignore: ignore, finish: finisher, state: state, records: records, books: books, rules: rules, home: home, emits: emits}
	r.restart(t, nil)
	return r
}

func (r *rig) restart(
	t *testing.T,
	bundled []byte,
) {
	t.Helper()
	r.reg = registry.New(r.records, r.books, emitter{})
	ports := r.ports
	ports.Registry = r.reg
	ports.Bundled = bundled
	ext := extension.New(t.Context(), ports)
	t.Cleanup(func() { require.NoError(t, ext.Shutdown(context.Background())) })
	r.ext = ext
}

type clockWaiter struct {
	at   time.Time
	fire chan time.Time
}

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []clockWaiter
	armed   chan time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Unix(0, 0), armed: make(chan time.Duration, 64)}
}

func (c *fakeClock) After(
	delay time.Duration,
) (
	fire <-chan time.Time,
) {
	c.mu.Lock()
	ready := make(chan time.Time, 1)
	c.waiters = append(c.waiters, clockWaiter{at: c.now.Add(delay), fire: ready})
	c.mu.Unlock()
	c.armed <- delay
	return ready
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	delta time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(delta)
	pending := c.waiters[:0]
	for _, waiter := range c.waiters {
		if waiter.at.After(c.now) {
			pending = append(pending, waiter)
			continue
		}
		waiter.fire <- c.now
	}
	c.waiters = pending
}

func (c *fakeClock) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.waiters = nil
	for {
		select {
		case <-c.armed:
		default:
			return
		}
	}
}

func (c *fakeClock) awaitArmed(
	t *testing.T,
	delay time.Duration,
) {
	t.Helper()
	for {
		if c.nextArmed(t) == delay {
			return
		}
	}
}

func (c *fakeClock) nextArmed(
	t *testing.T,
) (
	delay time.Duration,
) {
	t.Helper()
	select {
	case delay = <-c.armed:
		return delay
	case <-t.Context().Done():
		require.FailNow(t, "timer never armed")
		return 0
	}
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

const (
	holdScript = `trap 'echo term > "$1"' TERM; echo ready; while :; do sleep 100 & wait $!; done`
	termOutput = "term\n"
)

func (r *rig) hold(
	t *testing.T,
) (
	proc *broker.Process,
	signalled string,
) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	signalled = filepath.Join(dir, "signalled")
	require.NoError(t, syscall.Mkfifo(signalled, 0o600))
	proc, err = r.broker.Run(t.Context(), broker.Spec{
		Owner:    demoID,
		Template: "sh",
		Program:  "sh",
		Args:     []string{"-c", holdScript, "sh", signalled},
		Dir:      dir,
		Roots:    []string{dir},
		Origin:   domain.UserOrigin(),
	})
	require.NoError(t, err)
	t.Cleanup(proc.Drop)
	_, err = proc.Read(t.Context())
	require.NoError(t, err)
	return proc, signalled
}

func TestLifecycle(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	require.NoError(t, r.ext.Enable(t.Context(), demoID))
	require.NoError(t, r.callTimes(t, 1))
	require.Equal(t, 1, r.guest.instances())

	r.guest.failure = &crash.Error{Action: "action", Cause: errors.New("trap")}
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrFailed)
	r.guest.failure = nil
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	r.ext.Restart(demoID)
	require.NoError(t, r.callTimes(t, 1))

	require.NoError(t, r.ext.Disable(t.Context(), demoID))
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	require.NoError(t, r.ext.Remove(t.Context(), demoID))
	require.NoDirExists(t, filepath.Join(r.home, string(demoID)))
	require.Nil(t, r.held(t))
}

func TestStatus_CountsCallsATimeoutAndACrash(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.callTimes(t, 1))
	r.guest.failure = budget.ErrWallClock
	require.ErrorIs(t, r.callTimes(t, 1), budget.ErrWallClock)
	r.guest.failure = &crash.Error{Action: "action", Cause: budget.ErrWallClock}
	require.Error(t, r.callTimes(t, 1))

	status, err := r.ext.Status(demoID)

	require.NoError(t, err)
	require.Equal(t, uint64(3), status.Calls)
	require.Equal(t, uint64(2), status.Timeouts)
	require.Equal(t, uint64(1), status.Crashes)
	require.Equal(t, "wall-clock", status.LastLimit)
	require.Equal(t, 3, status.CacheEntries)
	require.Positive(t, status.P95)
}

func TestDefaultLimits_DrainTenSecondsThenSigtermAndFiveSecondsThenSigkill(t *testing.T) {
	limits := broker.DefaultLimits()

	require.Equal(t, 10*time.Second, limits.DrainWait)
	require.Equal(t, 5*time.Second, limits.Grace)
}

type stopCase struct {
	name  string
	setup func(t *testing.T, r *rig)
	run   func(t *testing.T, r *rig) error
}

func disableStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	return r.ext.Disable(context.Background(), demoID)
}

func updateStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	_, err := r.installAt(t, nextVersion, identity)
	return err
}

func revokeStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	grantID := firstGrant(t, r)
	err := r.ext.Approve(context.Background(), grantID, decision())
	if err != nil {
		return err
	}
	return r.ext.Revoke(context.Background(), grantID, decision())
}

func shutdownStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	return r.ext.Shutdown(context.Background())
}

func uninstallSetup(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Disable(context.Background(), demoID))
	r.clock.forget()
}

func uninstallStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	return r.ext.Remove(context.Background(), demoID)
}

func noSetup(
	t *testing.T,
	r *rig,
) {
	t.Helper()
}

func startStop(
	t *testing.T,
	r *rig,
	run func(t *testing.T, r *rig) error,
) (
	stopped <-chan error,
) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- run(t, r) }()
	return done
}

func TestStops_DrainThenSigtermThenSigkill(t *testing.T) {
	limits := broker.DefaultLimits()
	tests := []stopCase{
		{"disable", noSetup, disableStop},
		{"update", noSetup, updateStop},
		{"revoke", noSetup, revokeStop},
		{"shutdown", noSetup, shutdownStop},
		{"uninstall", uninstallSetup, uninstallStop},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, 1))
			tt.setup(t, r)
			proc, signalled := r.hold(t)
			stopped := startStop(t, r, tt.run)

			r.clock.awaitArmed(t, limits.DrainWait)
			r.clock.advance(limits.DrainWait)
			r.clock.awaitArmed(t, limits.Grace)
			signal, err := os.ReadFile(signalled)
			require.NoError(t, err)
			require.Equal(t, termOutput, string(signal))
			r.clock.advance(limits.Grace)

			_, err = proc.Wait(t.Context())
			require.ErrorIs(t, err, model.ErrCancelled)
			require.NoError(t, <-stopped)
		})
	}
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

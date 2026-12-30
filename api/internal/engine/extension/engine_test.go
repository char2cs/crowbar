package extension_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/catalogue"
	"github.com/char2cs/crowbar/api/internal/domain/extension/pull"
	"github.com/char2cs/crowbar/api/internal/domain/extension/slot"
	domainsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/storage"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
	portsignal "github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	portstorage "github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	portthread "github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	runguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const (
	demoID       = domainextension.ID("demo")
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
	mu     sync.Mutex
	items  map[K]T
	key    func(T) K
	found  func()
	refuse error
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
	if m.found != nil {
		m.found()
	}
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
	if m.refuse != nil {
		return m.refuse
	}
	m.items[m.key(item)] = item
	return nil
}

func (m *memory[T, K]) Delete(
	_ context.Context,
	id K,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.refuse != nil {
		return m.refuse
	}
	delete(m.items, id)
	return nil
}

func (m *memory[T, K]) Atomically(
	_ context.Context,
	fn func(tx portstore.Tx[T, K]) error,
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
	*record.Revision,
	error,
) {
	var records []record.Revision
	err := t.db.WithContext(ctx).Where("space = ?", spaceID).Limit(1).Find(&records).Error
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func (t revisionTx) FindAll(
	ctx context.Context,
) (
	records []record.Revision,
	err error,
) {
	err = t.db.WithContext(ctx).Find(&records).Error
	return records, err
}

func (t revisionTx) Save(
	ctx context.Context,
	entry record.Revision,
) error {
	return t.db.WithContext(ctx).Save(&entry).Error
}

func (t revisionTx) Delete(
	ctx context.Context,
	spaceID string,
) error {
	return t.db.WithContext(ctx).Delete(&record.Revision{}, "space = ?", spaceID).Error
}

func (t revisionTx) Native() any { return t.db }

type gormTransactions struct {
	db *gorm.DB
}

func (g gormTransactions) Atomically(
	ctx context.Context,
	fn func(tx portstore.Tx[record.Revision, string]) error,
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
	hears      bool
	refusal    wittypes.Error
	mu         sync.Mutex
	calls      []guestCall
	opened     int
	compiles   int
	compileErr error
	openErr    error
	closeErr   error
	unloaded   int
	loaded     int
	hosts      []wit.Imports
	during     func()
	within     func(ctx context.Context)
	outcome    wittypes.ToolOutcome
	migrated   witabi.Result[witabi.Unit, string]
	failure    error
	trap       error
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

func (g *guest) forget() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls, g.hosts = nil, nil
	g.opened, g.compiles, g.unloaded, g.loaded = 0, 0, 0, 0
}

func (g *guest) answer() string {
	if g.value == "" {
		return "done"
	}
	return g.value
}

func (g *guest) modules() (
	compiled int,
	closed int,
) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.loaded, g.unloaded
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
	if !i.guest.hears && startedEvent(export, args) {
		return []any{witabi.Result[witabi.Unit, wittypes.Error]{}}, nil
	}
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
		if i.guest.failure != nil {
			return nil, i.guest.failure
		}
		if i.guest.refusal != nil {
			return []any{witabi.Result[witabi.Unit, wittypes.Error]{Failed: true, Err: i.guest.refusal}}, nil
		}
		return []any{witabi.Result[witabi.Unit, wittypes.Error]{}}, nil
	case "slot":
		return []any{[][]wittypes.SlotItem{i.guest.items}}, nil
	case "serve":
		return []any{witabi.Result[string, wittypes.Error]{Ok: "{}"}}, nil
	case "migrate":
		return []any{i.guest.migrated}, i.guest.trap
	}
	return nil, nil
}

func startedEvent(
	export string,
	args []any,
) bool {
	return export == "on-event" && args[1] == event.CrowbarStarted.String()
}

func (guestInstance) Usage() runguest.Usage {
	return runguest.Usage{Held: true, Memory: 4096}
}

func (i guestInstance) Close(
	_ context.Context,
) error {
	return i.guest.closeErr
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
	if f.guest.compileErr != nil {
		return nil, f.guest.compileErr
	}
	f.guest.loaded++
	return idleModule{guest: f.guest}, nil
}

type idleModule struct {
	loader.Module
	guest *guest
}

func (m idleModule) Close(
	_ context.Context,
) error {
	m.guest.mu.Lock()
	defer m.guest.mu.Unlock()
	m.guest.unloaded++
	return nil
}

func (f fakeWasm) Instantiate(
	_ context.Context,
	_ loader.Module,
	imports wit.Imports,
	_ runguest.Limits,
) (
	runguest.Instance,
	error,
) {
	f.guest.mu.Lock()
	defer f.guest.mu.Unlock()
	if f.guest.openErr != nil {
		return nil, f.guest.openErr
	}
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

type Set struct {
	spaces []space.Space
}

func (o Set) Get(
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

func (o Set) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return o.spaces, nil
}

type ignoreCall struct {
	space    string
	key      shape.FolderKey
	patterns []string
}

type recordingIgnore struct {
	mu     sync.Mutex
	calls  []ignoreCall
	during func()
}

func (r *recordingIgnore) SetIgnorePatterns(
	_ context.Context,
	_ domainextension.ID,
	spaceID string,
	key shape.FolderKey,
	patterns []string,
) error {
	if r.during != nil {
		r.during()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, ignoreCall{space: spaceID, key: key, patterns: patterns})
	return nil
}

type ownedFolders struct {
	folders []folder.Folder
}

func (o ownedFolders) List(
	_ context.Context,
	_ domainextension.ID,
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

func worktreeRow() ownedFolders {
	return ownedFolders{folders: []folder.Folder{{OwnerKey: "worktree-a"}}}
}

type unlistedRows struct {
	ownedFolders
}

func (unlistedRows) List(
	context.Context,
	domainextension.ID,
	string,
) (
	[]folder.Folder,
	error,
) {
	return nil, nil
}

func (r *rig) listRows(
	t *testing.T,
) {
	t.Helper()
	r.ports.Folders.Lister = worktreeRow()
	r.restart(t, nil)
}

type pretendAlarm struct {
	fired chan struct{}
}

func newPretendAlarm() pretendAlarm {
	return pretendAlarm{fired: make(chan struct{}, 1)}
}

func (pretendAlarm) Arm(
	time.Time,
) error {
	return nil
}

func (a pretendAlarm) Fired() <-chan struct{} {
	return a.fired
}

func (pretendAlarm) Close() error {
	return nil
}

type pretendZone struct{}

func (pretendZone) Resolve(
	string,
) (
	time.Time,
	error,
) {
	return time.Unix(0, 0), nil
}

func (pretendZone) Wall(
	moment time.Time,
) string {
	return moment.UTC().String()
}

func (pretendZone) Changed() <-chan struct{} {
	return nil
}

type countedRecords struct {
	*memory[record.Alarm, string]
	reads atomic.Int32
}

func (c *countedRecords) FindAll(
	ctx context.Context,
) (
	[]record.Alarm,
	error,
) {
	c.reads.Add(1)
	return c.memory.FindAll(ctx)
}

func (c *countedRecords) FindByKey(
	ctx context.Context,
	id string,
) (
	*record.Alarm,
	error,
) {
	c.reads.Add(1)
	return c.memory.FindByKey(ctx, id)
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
	_ domainextension.ID,
	_ string,
	_ string,
) (
	bool,
	error,
) {
	return false, nil
}

type allocatedUnder string

func (a allocatedUnder) Allocated(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	path string,
) (
	bool,
	error,
) {
	return path == string(a), nil
}

type unusedPaths struct{}

func (unusedPaths) Allocated(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type nothingToCommit struct{}

func (nothingToCommit) Check(
	_ string,
	_ []byte,
) error {
	return nil
}

func (nothingToCommit) Commit(
	_ context.Context,
	_ domainextension.ID,
	_ changeset.Changes,
	transaction func(write func(native any) error) error,
) error {
	return transaction(func(any) error { return nil })
}

type storageUsage struct{}

func (storageUsage) Used(
	_ context.Context,
	_ domainextension.ID,
) (
	uint64,
	error,
) {
	return 0, nil
}

type rig struct {
	ports   wire.Ports
	clock   *fakeClock
	ext     extension.Extension
	broker  broker.Broker
	reg     registry.Registry
	guest   *guest
	ignore  *recordingIgnore
	finish  *operationFinisher
	lease   *operationLease
	state   *os.Root
	records portstore.Backend[registry.Record, domainextension.ID]
	books   portstore.Backend[registry.Book, domainextension.ID]
	rules   *memory[record.Constraint, string]
	db      *gorm.DB
	home    string
	emits   *txEmitter
	signals *signaler
	grants  portsignal.Emitter
	retirer *settingRetirer
	limits  *toolLimits
}

type toolLimits struct {
	held []tool.Limits
	err  error
}

func (l *toolLimits) List(
	context.Context,
) (
	[]tool.Limits,
	error,
) {
	return l.held, l.err
}

func newRig(
	t *testing.T,
) (
	r *rig,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() {
		opened, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, opened.Close())
	})
	require.NoError(t, decoration.Migrate(db))
	home := t.TempDir()
	emits := &txEmitter{}
	signals := &signaler{}
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, state.Close()) })
	logger := slog.New(slog.DiscardHandler)
	clock := newFakeClock()
	engine, err := broker.New([]string{"PATH=" + os.Getenv("PATH")}, broker.DefaultLimits(), clock, t.TempDir(), t.TempDir(), &http.Transport{}, nil, &memoryKeychain{values: map[string]string{}}, logger)
	require.NoError(t, err)
	records := newMemory(func(item registry.Record) domainextension.ID { return item.ID })
	rules := newMemory(func(item record.Constraint) string { return item.Extension })
	books := newMemory(func(item registry.Book) domainextension.ID { return item.Extension })
	spaces := Set{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}, {ID: spaceTwo, Root: "/spaces/two"}}}
	ignored := &recordingIgnore{}
	finisher := &operationFinisher{failed: map[string]string{}}
	lease := &operationLease{lapsed: map[string]problem.Problem{}}
	taken := &guest{outcome: wittypes.ToolOutcomeDone{Value: wittypes.ToolResult{Text: "ok"}}}
	reg := registry.New(records, books, emitter{})
	retirer := &settingRetirer{}
	limits := &toolLimits{}
	ports := wire.Ports{
		Clock:       system.NewClock(),
		Alarms:      newPretendAlarm(),
		Zone:        pretendZone{},
		ToolLimits:  limits,
		Identifiers: mintedTrace{},
		Registry:    reg,
		Wasm:        fakeWasm{guest: taken, entries: 3},
		Broker:      engine,
		Logger:      logger,
		Home:        home,
		UserHome:    t.TempDir(),
		State:       state,
		Folders: wire.FolderPorts{
			Lister:      unlistedRows{worktreeRow()},
			Writer:      folderWriter{},
			Ignore:      ignored,
			Icons:       iconStore{},
			Allocator:   pathAllocator{},
			Allocations: unusedAllocations{},
			Allocated:   unusedPaths{},
		},
		Threads: port.ThreadPorts{
			Reader:  threadReader{},
			Creator: threadCreator{},
			Poster:  threadPoster{},
			Mover:   threadMover{},
			Deleter: threadDeleter{},
		},
		Operations: port.OperationPorts{
			Starter:  operationStarter{},
			Lease:    lease,
			Cancel:   operationCancel{},
			Finisher: finisher,
		},
		Storage: wire.StoragePorts{
			Entries: entryReader{},
			Writes:  entryWriter{},
			Batches: batchWriter{},
			Blobs:   blobReader{},
			Puts:    blobWriter{},
			Usage:   storageUsage{},
			Commits: nothingToCommit{},
		},
		Stores: wire.Stores{
			Alarms:      &countedRecords{memory: newMemory(func(item record.Alarm) string { return item.ID })},
			Idempotency: newMemory(func(item record.Idempotency) string { return item.Key }),
			Migration:   newMemory(func(item record.Migration) string { return item.Extension }),
			Constraints: rules,
			Revisions:   gormTransactions{db: db},
		},
		Spaces:   spaces,
		Settings: settingReader{},
		Retirer:  retirer,
		Emitter:  emits,
		Signals:  signals,
	}
	r = &rig{db: db, grants: emitter{}, ports: ports, clock: clock, broker: engine, reg: reg, guest: taken, ignore: ignored, finish: finisher, lease: lease, state: state, records: records, books: books, rules: rules, home: home, emits: emits, signals: signals, retirer: retirer, limits: limits}
	r.restart(t, nil)
	return r
}

func (r *rig) restart(
	t *testing.T,
	bundled []byte,
) {
	t.Helper()
	r.reg = registry.New(r.records, r.books, r.grants)
	ports := r.ports
	ports.Registry = r.reg
	ports.Bundled = bundled
	ext := extension.New(t.Context(), ports)
	t.Cleanup(func() { require.NoError(t, ext.Process.Shutdown(context.Background())) })
	r.ext = ext
}

type clockWaiter struct {
	at   time.Time
	fire func(at time.Time)
}

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []*clockWaiter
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
	ready := make(chan time.Time, 1)
	c.AfterFunc(delay, func() { ready <- c.Now() })
	return ready
}

func (c *fakeClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer budget.Timer,
) {
	c.mu.Lock()
	waiter := &clockWaiter{at: c.now.Add(delay), fire: func(time.Time) { fire() }}
	c.waiters = append(c.waiters, waiter)
	c.mu.Unlock()
	c.armed <- delay
	return &fakeTimer{clock: c, waiter: waiter}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	delta time.Duration,
) {
	now, due := c.expire(delta)
	for _, waiter := range due {
		waiter.fire(now)
	}
}

func (c *fakeClock) expire(
	delta time.Duration,
) (
	now time.Time,
	due []*clockWaiter,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(delta)
	c.waiters = slices.DeleteFunc(c.waiters, func(waiter *clockWaiter) bool {
		if waiter.at.After(c.now) {
			return false
		}
		due = append(due, waiter)
		return true
	})
	return c.now, due
}

func (c *fakeClock) waitingFor(
	delay time.Duration,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	due := c.now.Add(delay)
	return slices.ContainsFunc(c.waiters, func(waiter *clockWaiter) bool { return waiter.at.Equal(due) })
}

func (c *fakeClock) stop(
	waiter *clockWaiter,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	held := len(c.waiters)
	c.waiters = slices.DeleteFunc(c.waiters, func(other *clockWaiter) bool { return other == waiter })
	return len(c.waiters) < held
}

type fakeTimer struct {
	clock  *fakeClock
	waiter *clockWaiter
}

func (t *fakeTimer) Stop() bool {
	return t.clock.stop(t.waiter)
}

func (t *fakeTimer) Reset(
	delay time.Duration,
) bool {
	wasActive := t.clock.stop(t.waiter)
	t.clock.mu.Lock()
	defer t.clock.mu.Unlock()
	t.waiter.at = t.clock.now.Add(delay)
	t.clock.waiters = append(t.clock.waiters, t.waiter)
	return wasActive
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
		"tools/tidy_up.schema.json":  []byte(`{"type":"object"}`),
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
	return zipped(t, "demo-"+version+".crowbar-ext", releaseFiles(version, edit))
}

func zipped(
	t *testing.T,
	name string,
	files map[string][]byte,
) (
	path string,
) {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for member, content := range files {
		entry, err := writer.Create(member)
		require.NoError(t, err)
		_, err = entry.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	path = filepath.Join(t.TempDir(), name)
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
	require.NoError(t, r.state.WriteFile(safemode.ExitsFile, []byte(exits), 0o600))
}

func (r *rig) callTimes(
	t *testing.T,
	count int,
) (
	err error,
) {
	t.Helper()
	for range count {
		_, err = r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
	}
	return err
}

func (r *rig) install(
	t *testing.T,
) {
	t.Helper()
	_, _, err := r.ext.Package.Install(t.Context(), packageOf(t))
	require.NoError(t, err)
}

func (r *rig) turnOn(
	t *testing.T,
) {
	t.Helper()
	r.install(t)
	r.enable(t)
	require.NoError(t, inflight.WriteMarker(r.state, inflight.Marker{Clean: true}))
	r.guest.forget()
}

func (r *rig) enable(
	t *testing.T,
) {
	t.Helper()
	defer extension.DeliverInline(t, r.ext)()
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
}

const (
	holdScript = `trap 'echo term > "$1"' TERM; echo ready; while :; do sleep 100 & wait $!; done`
	termOutput = "term\n"
)

func (r *rig) hold(
	t *testing.T,
) (
	proc broker.Process,
	signalled string,
) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	signalled = filepath.Join(dir, "signalled")
	require.NoError(t, syscall.Mkfifo(signalled, 0o600))
	proc, err = r.broker.Runner.Run(t.Context(), launch.Spec{
		Owner:    demoID,
		Template: "sh",
		Program:  "sh",
		Args:     []string{"-c", holdScript, "sh", signalled},
		Dir:      dir,
		Roots:    []string{dir},
		Origin:   event.UserOrigin(),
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

	require.ErrorIs(t, r.callTimes(t, 1), fault.ErrUnavailable)

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	require.NoError(t, r.callTimes(t, 1))
	require.Equal(t, 2, r.guest.instances())

	r.guest.failure = &crash.Error{Action: "action", Cause: errors.New("trap")}
	require.ErrorIs(t, r.callTimes(t, 1), fault.ErrFailed)
	r.guest.failure = nil
	require.NoError(t, r.callTimes(t, 1))

	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
	require.ErrorIs(t, r.callTimes(t, 1), fault.ErrUnavailable)

	require.NoError(t, r.ext.Package.Remove(t.Context(), demoID))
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

	status, err := r.ext.Registry.Status(demoID)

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
	return r.ext.Power.Disable(context.Background(), demoID)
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
	err := r.ext.Grant.Approve(context.Background(), grantID, decision())
	if err != nil {
		return err
	}
	return r.ext.Grant.Revoke(context.Background(), grantID, decision())
}

func shutdownStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	return r.ext.Process.Shutdown(context.Background())
}

func uninstallSetup(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Power.Disable(context.Background(), demoID))
	r.clock.forget()
}

func uninstallStop(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	return r.ext.Package.Remove(context.Background(), demoID)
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
			require.ErrorIs(t, err, fault.ErrCancelled)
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
			require.Empty(t, r.ext.View.Catalogue().Interfaces)
		}},
		{"shuts down once", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.NoError(t, r.ext.Process.Shutdown(context.Background()))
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
		rootImport + "/local",
		rootImport + "/wire",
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
	for _, tree := range []string{"internal", "port", "registry", "runtime", "broker", "local", "wire", "submit", "view", "shape", "record"} {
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

func TestEventAtomic_EmitReachesTheEmitterInsideAHostTransaction(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.within = func(ctx context.Context) {
		if len(r.guest.hosts) == 0 {
			return
		}
		r.guest.within = nil
		_, err := r.guest.hosts[0].Events.Emit(ctx, "demo.changed", "{}")
		require.NoError(t, err)
	}

	_, err := r.ext.Action.Action(context.Background(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")

	require.NoError(t, err)
	txs := r.emits.transactions()
	require.Len(t, txs, 1)
	require.IsType(t, &gorm.DB{}, txs[0])
}

func TestProviderRouter(t *testing.T) {
	tests := []struct {
		name       string
		lane       interopport.InteropLane
		prepare    func(t *testing.T, r *rig)
		wantErr    error
		wantResult string
		wantServed int
	}{
		{"serves on the user lane", interopport.InteropUserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"serves on the background lane", interopport.InteropBackgroundLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, nil, "{}", 1},
		{"refuses a provider that is off", interopport.InteropUserLane, func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, fault.ErrUnavailable, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			result, err := extension.NewProviders(t, r.ext).Serve(
				context.Background(), demoID, tt.lane, "demo.iface", "fn", "{}", model.Context{Origin: event.UserOrigin()}, bound.ContextChain{},
			)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantResult, result)
			require.Len(t, r.guest.called("serve"), tt.wantServed)
		})
	}
}

func TestSafemodeDisabler(t *testing.T) {
	exits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name        string
		exits       string
		wantBlamed  []domainextension.ID
		wantCallErr error
	}{
		{"keeps extensions on after a clean history", "", nil, nil},
		{"turns off every installed extension once three exits blame one", exits, []domainextension.ID{demoID}, fault.ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Process.Boot(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantBlamed, blamed)
			_, callErr := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			require.ErrorIs(t, callErr, tt.wantCallErr)
		})
	}
}

func TestATimerIsHandedToTheCourier(t *testing.T) {
	tests := []struct {
		name    string
		subject schedule.Subject
		want    courier.Errand
	}{
		{"of an open space", schedule.Subject{SpaceID: spaceOne}, courier.Errand{Extension: demoID, Event: "timer:poll", SpaceID: spaceOne}},
		{"of an open thread", schedule.Subject{ThreadID: "t1"}, courier.Errand{Extension: demoID, Event: "timer:poll", ThreadID: "t1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			errands := extension.RecordErrands(t, r.ext)

			extension.NewDispatcher(t, r.ext).Dispatch(t.Context(), schedule.Tick{Extension: demoID, Event: "timer:poll", Subject: tt.subject})

			require.Equal(t, []courier.Errand{tt.want}, errands.Sent)
		})
	}
}

func eventNames(
	calls []guestCall,
) (
	names []any,
) {
	for _, invocation := range calls {
		names = append(names, invocation.args[1])
	}
	return names
}

func TestStart(t *testing.T) {
	compileFailure := errors.New("cannot compile")
	tests := []struct {
		name         string
		compileErr   error
		calls        int
		wantCompiles int
		wantOpened   int
		wantErr      error
	}{
		{"compiles and opens once for a run of calls", nil, 3, 1, 1, nil},
		{"reports a component that cannot compile", compileFailure, 1, 1, 0, compileFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.compiles = 0
			r.guest.compileErr = tt.compileErr

			err := r.callTimes(t, tt.calls)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantCompiles, r.guest.compiles)
			require.Equal(t, tt.wantOpened, r.guest.instances())
		})
	}
}

func TestContaining(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(r *rig) error
	}{
		{"an action marks the extension in flight", func(r *rig) error {
			_, err := r.ext.Action.Action(ctx, demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			return err
		}},
		{"a pulled slot marks the extension in flight", func(r *rig) error {
			_, err := r.ext.Dispatch.Slot(ctx, demoID, "new-thread.footer", []shape.CallContext{inSpaceOne()})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			during := markerSeenDuringCalls(t, r)

			require.NoError(t, tt.call(r))

			require.Equal(t, []domainextension.ID{demoID}, during.IDs)
			after, err := inflight.ReadMarker(r.state)
			require.NoError(t, err)
			require.Empty(t, after.IDs)
		})
	}
}

func markerSeenDuringCalls(
	t *testing.T,
	r *rig,
) (
	seen *inflight.Marker,
) {
	t.Helper()
	seen = &inflight.Marker{}
	r.guest.during = func() {
		marker, err := inflight.ReadMarker(r.state)
		require.NoError(t, err)
		*seen = marker
	}
	return seen
}

func TestOn(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
		want bool
	}{
		{"an extension that is not installed is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
		}, false},
		{"an enabled extension is on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, true},
		{"a disabled extension is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
		}, false},
		{"calls that crash leave it on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			r.guest.failure = &crash.Error{Action: "action", Cause: errors.New("trap")}
			for range ceiling.FailuresInARow * 2 {
				require.ErrorIs(t, r.callTimes(t, 1), fault.ErrFailed)
			}
		}, true},
		{"one that cannot start is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			crashDemo(t, r)
		}, false},
		{"a restart of one that could not start turns it on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			crashDemo(t, r)
			r.ext.Power.Restart(demoID)
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.run(t, r)

			require.Equal(t, tt.want, r.ext.Registry.On(demoID))
		})
	}
}

var _ extui.Presence = extension.Extension{}.Display

type displayCase struct {
	name    string
	off     bool
	id      domainextension.ID
	display string
	enabled bool
}

func TestDisplay(t *testing.T) {
	tests := []displayCase{
		{name: "an enabled extension", id: demoID, display: "Demo", enabled: true},
		{name: "an installed extension that is off", off: true, id: demoID, display: "Demo"},
		{name: "an unknown extension", id: "ghost"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c displayCase) check(t *testing.T) {
	r := newRig(t)
	r.install(t)
	if !c.off {
		require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	}

	name, enabled := r.ext.Display.Display(c.id)

	assert.Equal(t, c.display, name)
	assert.Equal(t, c.enabled, enabled)
}

func TestOperationLedger(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"a started operation is failed as off when its owner goes off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			id, err := extension.StartOperation(t.Context(), t, r.ext, demoID)
			require.NoError(t, err)

			require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))

			require.Equal(t, "Demo is off", r.finish.reasonOf(id))
		}},
		{"an operation of another extension keeps running", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			id, err := extension.StartOperation(t.Context(), t, r.ext, "other")
			require.NoError(t, err)

			require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))

			require.Empty(t, r.finish.reasonOf(id))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

type batchWriter struct{}

func (batchWriter) Batch(
	_ context.Context,
	_ domainextension.ID,
	_ []storageop.StorageOp,
) error {
	return nil
}

type blobReader struct{}

func (blobReader) GetBlob(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	data []byte,
	found bool,
	err error,
) {
	return nil, false, nil
}

func (blobReader) ListBlobs(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type blobWriter struct{}

func (blobWriter) PutBlob(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ []byte,
) error {
	return nil
}

func (blobWriter) DeleteBlob(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) error {
	return nil
}

type emitter struct{}

func (emitter) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	return nil
}

type txEmitter struct {
	mu     sync.Mutex
	refuse error
	txs    []any
}

func (e *txEmitter) Emit(
	_ context.Context,
	tx any,
	_ event.Fact,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.refuse != nil {
		return e.refuse
	}
	e.txs = append(e.txs, tx)
	return nil
}

func (e *txEmitter) transactions() []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]any(nil), e.txs...)
}

type signaler struct {
	mu   sync.Mutex
	sent []event.Signal
	on   func(sig event.Signal)
}

func (s *signaler) Signal(
	sig event.Signal,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, sig)
	if s.on != nil {
		s.on(sig)
	}
}

func (s *signaler) named(
	name event.Name,
) (
	sent []event.Signal,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sig := range s.sent {
		if sig.Name == name {
			sent = append(sent, sig)
		}
	}
	return sent
}

type entryReader struct{}

func (entryReader) Get(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	entry storage.Entry,
	found bool,
	err error,
) {
	return storage.Entry{}, false, nil
}

func (entryReader) List(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type entryWriter struct{}

func (entryWriter) Set(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ []byte,
	_ *uint64,
) (
	uint64,
	error,
) {
	return 0, nil
}

func (entryWriter) Delete(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ *uint64,
) error {
	return nil
}

type folderLister struct{}

func (folderLister) List(
	_ context.Context,
	_ domainextension.ID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return nil, nil
}

type folderWriter struct{}

func (folderWriter) Upsert(
	_ context.Context,
	_ domainextension.ID,
	_ model.FolderSpec,
	_ uint64,
) (
	folder.Folder,
	error,
) {
	return folder.Folder{}, nil
}

func (folderWriter) Remove(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ model.FolderKey,
) error {
	return nil
}

type iconStore struct{}

func (iconStore) PutIcon(
	_ context.Context,
	_ []byte,
) (
	string,
	error,
) {
	return "", nil
}

type ignoreSetter struct{}

func (ignoreSetter) SetIgnorePatterns(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ model.FolderKey,
	_ []string,
) error {
	return nil
}

type operationCancel struct{}

func (operationCancel) Cancelled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return false, nil
}

type operationFinisher struct {
	mu     sync.Mutex
	failed map[string]string
}

func (*operationFinisher) Succeed(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}

func (f *operationFinisher) Fail(
	_ context.Context,
	id string,
	reason string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed[id] = reason
	return nil
}

func (f *operationFinisher) reasonOf(
	id string,
) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failed[id]
}

type operationLease struct {
	mu     sync.Mutex
	lapsed map[string]problem.Problem
}

func (*operationLease) Hold(
	string,
) func() {
	return func() {}
}

func (l *operationLease) Lapse(
	_ context.Context,
	id string,
	failure problem.Problem,
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lapsed[id] = failure
	return nil
}

func (l *operationLease) reasons() map[string]problem.Problem {
	l.mu.Lock()
	defer l.mu.Unlock()
	return maps.Clone(l.lapsed)
}

func (*operationLease) Progress(
	_ context.Context,
	_ string,
	_ *uint8,
	_ string,
) error {
	return nil
}

func (*operationLease) SaveState(
	_ context.Context,
	_ string,
	_ json.RawMessage,
) error {
	return nil
}

type mintedTrace struct{}

func (mintedTrace) New() string { return "minted-trace" }

type operationStarter struct{}

func (operationStarter) Start(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ operation.Kind,
	label string,
	_ model.FolderKey,
	_ thread.ID,
	_ event.Origin,
) (
	string,
	error,
) {
	if label == "job" {
		return "op-1", nil
	}
	return label, nil
}

type pathAllocator struct{}

func (pathAllocator) AllocatePath(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ string,
	_ model.FolderKey,
) (
	string,
	error,
) {
	return "", nil
}

type settingReader struct{}

func (settingReader) Get(
	_ context.Context,
	_ setting.Key,
	_ string,
) (
	value setting.Value,
	found bool,
	err error,
) {
	return setting.Value{}, false, nil
}

type spaceReader struct{}

func (spaceReader) Get(
	_ context.Context,
	_ string,
) (
	space.Space,
	error,
) {
	return space.Space{}, nil
}

func (spaceReader) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return nil, nil
}

type store struct{}

func (store) FindByKey(
	_ context.Context,
	_ string,
) (
	*storage.Entry,
	error,
) {
	return nil, nil
}

func (store) Save(
	_ context.Context,
	_ storage.Entry,
) error {
	return nil
}

func (store) Delete(
	_ context.Context,
	_ string,
) error {
	return nil
}

type storeTx struct{ store }

func (storeTx) FindAll(
	_ context.Context,
) (
	[]storage.Entry,
	error,
) {
	return nil, nil
}

func (storeTx) Native() any {
	return nil
}

type storeAtomic struct{}

func (storeAtomic) Atomically(
	_ context.Context,
	_ func(tx portstore.Tx[storage.Entry, string]) error,
) error {
	return nil
}

type threadCreator struct{}

func (threadCreator) Create(
	_ context.Context,
	_ domainextension.ID,
	_ threadview.ThreadSpec,
) (
	thread.ID,
	error,
) {
	return "", nil
}

type threadDeleter struct{}

func (threadDeleter) Delete(
	_ context.Context,
	_ thread.ID,
) error {
	return nil
}

type threadMover struct{}

func (threadMover) Move(
	_ context.Context,
	_ domainextension.ID,
	_ thread.ID,
	_ model.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	return nil
}

type threadPoster struct{}

func (threadPoster) Post(
	_ context.Context,
	_ thread.ID,
	_ string,
) error {
	return nil
}

type threadReader struct{}

func (threadReader) Get(
	_ context.Context,
	_ thread.ID,
) (
	threadview.ThreadInfo,
	error,
) {
	return threadview.ThreadInfo{}, nil
}

func (threadReader) List(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return nil, nil
}

var (
	_ portstorage.BatchWriter                 = batchWriter{}
	_ portstorage.BlobReader                  = blobReader{}
	_ portstorage.BlobWriter                  = blobWriter{}
	_ portsignal.Emitter                      = emitter{}
	_ portsignal.Sender                       = (*signaler)(nil)
	_ portstorage.EntryReader                 = entryReader{}
	_ portstorage.EntryWriter                 = entryWriter{}
	_ portfolder.Lister                       = folderLister{}
	_ portfolder.Writer                       = folderWriter{}
	_ portfolder.IconStore                    = iconStore{}
	_ portfolder.IgnoreSetter                 = ignoreSetter{}
	_ portoperation.Canceller                 = operationCancel{}
	_ portoperation.Finisher                  = (*operationFinisher)(nil)
	_ portoperation.Lease                     = &operationLease{}
	_ portoperation.Starter                   = operationStarter{}
	_ portfolder.PathAllocator                = pathAllocator{}
	_ portspace.SettingReader                 = settingReader{}
	_ portspace.Reader                        = spaceReader{}
	_ portstore.Keyed[storage.Entry, string]  = store{}
	_ portstore.Tx[storage.Entry, string]     = storeTx{}
	_ portstore.Atomic[storage.Entry, string] = storeAtomic{}
	_ portthread.Creator                      = threadCreator{}
	_ portthread.Deleter                      = threadDeleter{}
	_ portthread.Mover                        = threadMover{}
	_ portthread.Poster                       = threadPoster{}
	_ portthread.Reader                       = threadReader{}
)

func TestFootersFooter(t *testing.T) {
	branch := "main"
	offered := wittypes.SlotItemFooter{Value: wittypes.Footer{
		Submit: "demo.new-thread",
		Fields: []wittypes.Field{{Id: "branch", Default: &branch}, {Id: "name"}},
	}}
	tests := []struct {
		name  string
		items []wittypes.SlotItem
		want  pull.Answer
	}{
		{
			name:  "a footer carries its submit action and field defaults",
			items: []wittypes.SlotItem{offered},
			want: pull.Answer{
				Submit: "demo.new-thread",
				Fields: []pull.Field{{ID: "branch", Default: &branch}, {ID: "name"}},
			},
		},
		{name: "no footer item answers nothing", items: nil, want: pull.Answer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.items = tt.items

			got, err := footer.NewFooters(r.ext.Space, r.ext.Dispatch).Footer(t.Context(), pull.Input{Ext: demoID, Space: spaceOne, Folder: "folder-1"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("slot")
			require.Len(t, calls, 1)
			assert.Equal(t, "new-thread.footer", calls[0].args[0])
			assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), "F0:mode F1:new")
		})
	}
}

type slotCallerCase struct {
	name string
	call slot.Call
	want []string
}

func TestSlotCallerSlot(t *testing.T) {
	tests := []slotCallerCase{
		{
			name: "an import call in an owned folder",
			call: slot.Call{Space: spaceOne, Folder: "folder-1", OwnerKey: "worktree-a", Mode: slot.ModeImport},
			want: []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "F0:mode F1:import", "Origin:{Value:slot}"},
		},
		{
			name: "a new call at space level",
			call: slot.Call{Space: spaceTwo, Mode: slot.ModeNew},
			want: []string{"SpaceId:space-2", "SpaceRoot:/spaces/two", "F0:mode F1:new", "FolderKey:<nil>"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c slotCallerCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	items, err := footer.NewSlotCaller(r.ext.Space, r.ext.Dispatch).Slot(t.Context(), demoID, "new-thread.footer", c.call)

	require.NoError(t, err)
	assert.Empty(t, items)
	calls := r.guest.called("slot")
	require.Len(t, calls, 1)
	assert.Equal(t, "new-thread.footer", calls[0].args[0])
	for _, fragment := range c.want {
		assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), fragment)
	}
}

func TestSubmitsSubmit(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  domainsubmit.Result
	}{
		{name: "a returned folder is the result", value: `{"folder":"worktree-a"}`, want: domainsubmit.Result{Folder: "worktree-a"}},
		{name: "an empty answer returns no folder", value: " ", want: domainsubmit.Result{}},
		{name: "an answer without a folder returns none", value: `{}`, want: domainsubmit.Result{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value

			got, err := submit.NewSubmits(r.ext.Space, r.ext.Action).Submit(t.Context(), domainsubmit.Call{
				Ext:       demoID,
				Submit:    "demo.new-thread",
				Values:    []byte(`{"branch":"x"}`),
				Space:     spaceOne,
				Folder:    "folder-1",
				OwnerKey:  "repo:/work",
				Thread:    "thread-1",
				Key:       "key-1",
				Operation: "op-1",
			})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			assert.Equal(t, "demo.new-thread", calls[0].args[0])
			assert.JSONEq(t, `{"branch":"x"}`, fmt.Sprint(calls[0].args[2]))
			built, isContext := calls[0].args[1].(wittypes.Context)
			require.True(t, isContext)
			assert.Equal(t, wittypes.OriginUser{}, built.Origin)
			assert.Equal(t, "folder-1", *built.FolderId)
			assert.Equal(t, "repo:/work", *built.FolderKey)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Equal(t, "thread-1", *built.PendingThreadId)
			assert.Equal(t, "key-1", *built.IdempotencyKey)
		})
	}
}

func TestSubmitsSubmit_Refuses(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		failure error
	}{
		{name: "a guest failure", value: "{}", failure: errors.New("guest failed")},
		{name: "an answer that is not json", value: "done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value
			r.guest.failure = tt.failure

			_, err := submit.NewSubmits(r.ext.Space, r.ext.Action).Submit(t.Context(), domainsubmit.Call{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne})

			require.Error(t, err)
		})
	}
}

func TestRetriesSubmit(t *testing.T) {
	tests := []struct {
		name    string
		consent consent.DeleteConsent
		want    wittypes.DeleteConsent
	}{
		{name: "keeping work at risk", consent: consent.KeepWorkAtRisk, want: wittypes.DeleteConsentKeepWorkAtRisk},
		{name: "discarding work at risk", consent: consent.DiscardWorkAtRisk, want: wittypes.DeleteConsentDiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = `{"folder":"worktree-a"}`

			got, err := submit.NewRetries(r.ext.Space, r.ext.Action).Submit(t.Context(), call.RetryCall{
				Ext:        demoID,
				Submit:     "demo.new-thread",
				Values:     []byte(`{}`),
				Space:      spaceOne,
				Folder:     "folder-1",
				Thread:     "thread-1",
				RetryOf:    "worktree-a",
				RetryState: []byte(`{"sha":"abc"}`),
				Key:        "attempt-2",
				Operation:  "op-1",
				Origin:     event.UserOrigin(),
				Consent:    tt.consent,
			})

			require.NoError(t, err)
			assert.Equal(t, domainsubmit.Result{Folder: "worktree-a"}, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			built, isContext := calls[0].args[1].(wittypes.Context)
			require.True(t, isContext)
			assert.Equal(t, "worktree-a", *built.RetryOf)
			assert.JSONEq(t, `{"sha":"abc"}`, *built.RetryState)
			assert.Equal(t, "attempt-2", *built.IdempotencyKey)
			assert.Equal(t, tt.want, *built.Consent)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Nil(t, built.PendingThreadId)
		})
	}
}

func TestRetriesSubmit_RefusesAGuestFailure(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.failure = errors.New("guest failed")

	_, err := submit.NewRetries(r.ext.Space, r.ext.Action).Submit(t.Context(), call.RetryCall{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne, Origin: event.UserOrigin()})

	require.Error(t, err)
}

type spaceOwnersCase struct {
	name string
	edit func(manifest string) string
	want []owned.Owner
}

func TestSpaceOwnersOwners(t *testing.T) {
	tests := []spaceOwnersCase{
		{name: "an owner that declares a remove", edit: owning, want: []owned.Owner{{ID: demoID, Name: "Demo", Enabled: true, Removes: true}}},
		{name: "an extension that owns no folder", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c spaceOwnersCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	assert.Equal(t, c.want, submit.NewSpaceOwners(r.ext.Space, r.ext.Action, r.reg.Declared).Owners())
}

type removeCase struct {
	name    string
	edit    func(manifest string) string
	missing bool
}

func TestSpaceOwnersRemove(t *testing.T) {
	tests := []removeCase{
		{name: "an owner that declares a remove", edit: owning},
		{name: "an extension that declares none", edit: identity, missing: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c removeCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)
	removal := owned.Removal{
		Owner:   demoID,
		Folder:  folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Origin:  event.UserOrigin(),
		Key:     "key/folder-1",
		Consent: consent.DiscardWorkAtRisk,
	}

	err := submit.NewSpaceOwners(r.ext.Space, r.ext.Action, r.reg.Declared).Remove(t.Context(), removal)

	calls := r.guest.called("action")
	if c.missing {
		require.ErrorIs(t, err, fault.ErrNotFound)
		assert.Empty(t, calls)
		return
	}
	require.NoError(t, err)
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.remove", calls[0].args[0])
	scope := fmt.Sprintf("%+v", calls[0].args[1])
	for _, fragment := range []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "FolderKey:", "IdempotencyKey:"} {
		assert.Contains(t, scope, fragment)
	}
}

func TestSpaceOwnersActRunsTheDeclaredActionWithTheStoredCall(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, owning)

	err := submit.NewSpaceOwners(r.ext.Space, r.ext.Action, r.reg.Declared).Act(t.Context(), owned.Action{
		Owner:     demoID,
		Folder:    folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Action:    "demo.discard",
		Values:    `{"a":1}`,
		Origin:    event.UserOrigin(),
		Key:       "key/folder-1",
		Consent:   consent.DiscardWorkAtRisk,
		Operation: "op-1",
		State:     []byte(`{"checked":true}`),
	})

	require.NoError(t, err)
	calls := r.guest.called("action")
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.discard", calls[0].args[0])
	scope := reflect.ValueOf(calls[0].args[1])
	for field, want := range map[string]string{"FolderKey": "repo", "IdempotencyKey": "key/folder-1", "RetryState": `{"checked":true}`} {
		assert.Equal(t, want, reflect.Indirect(scope.FieldByName(field)).String(), field)
	}
}

func TestRevisionsAdvance(t *testing.T) {
	r := newRig(t)
	revisions := r.ext

	first := revisions.Target.Advance(spaceOne)
	second := revisions.Target.Advance(spaceOne)
	other := revisions.Target.Advance(spaceTwo)

	assert.Equal(t, uint64(1), first)
	assert.Equal(t, uint64(2), second)
	assert.Equal(t, uint64(1), other)
}

func TestFolderConstraintsConstraints(t *testing.T) {
	stored := record.Constraint{
		Extension: demoID.String(),
		Folders:   []byte(`{"folder-1":[{"on":"file-write","effect":"deny","reason":"locked"}]}`),
	}
	tests := []struct {
		name   string
		folder string
		want   []ignore.Rule
	}{
		{"a folder with a stored rule", "folder-1", []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}},
		{"a folder without rules", "folder-2", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			require.NoError(t, r.rules.Save(t.Context(), stored))

			got, err := view.NewFolderConstraints(r.ext.View).Constraints(t.Context(), demoID.String(), tt.folder)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			held, err := r.ext.View.ConstraintsByFolder(t.Context(), demoID)
			require.NoError(t, err)
			assert.Len(t, held["folder-1"], 1)
			assert.Len(t, held, 1)
		})
	}
}

func TestCatalogueSourceCatalogue(t *testing.T) {
	provided := registry.Offer{ID: "forge", Provides: []registry.Interface{{
		Ref:       "forge:review@1.0.0",
		Functions: []registry.Function{{Name: "open"}, {Name: "close"}},
		Events:    []registry.Event{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
	}}}
	tests := []catalogueCase{
		{name: "nothing declared lists no interface", want: []catalogue.InterfaceView{}},
		{
			name:  "a declared provider lists its functions and events",
			offer: &provided,
			want: []catalogue.InterfaceView{{
				Interface: "forge:review",
				Version:   "1.0.0",
				Provider:  "forge",
				Functions: []string{"open", "close"},
				Events:    []catalogue.EventView{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type catalogueCase struct {
	name  string
	offer *registry.Offer
	want  []catalogue.InterfaceView
}

func (c catalogueCase) check(t *testing.T) {
	r := newRig(t)
	if c.offer != nil {
		require.NoError(t, r.reg.Installing.Install(t.Context(), registry.Candidate{ID: c.offer.ID, Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
		require.NoError(t, r.reg.Installing.Declare(t.Context(), *c.offer))
	}

	got := view.NewCatalogueSource(r.reg.Routing).Catalogue()

	assert.Equal(t, c.want, got.Interfaces)
	assert.Equal(t, r.ext.View.Catalogue().Revision, got.Revision)
}

func TestStatusesMapTheEngineStatus(t *testing.T) {
	tests := []struct {
		name  string
		calls int
		want  domainextension.Status
	}{
		{"an extension that never ran", 0, domainextension.Status{CacheEntries: 3}},
		{"an extension that served calls", 2, domainextension.Status{Instances: 1, MemoryBytes: 4096, Calls: 2, CacheEntries: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, tt.calls))

			status, err := view.NewStatuses(r.ext.Registry).Status(demoID)

			require.NoError(t, err)
			status.P50Millis, status.P95Millis = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}

func TestBootPassRun(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, view.Boot(r.ext.Process)(t.Context()))
}

func (f folderLister) ByKey(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := f.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (f folderLister) ByID(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := f.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (o ownedFolders) ByKey(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := o.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (o ownedFolders) ByID(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := o.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

type moduleCase struct {
	name string
	run  func(t *testing.T, r *rig)
}

func TestModules_AreClosedOnceTheirInstancesAreGone(t *testing.T) {
	cases := []moduleCase{
		{"a start and a stop", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, 1))
			require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
		}},
		{"an update with a migration", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, 1))
			_, err := r.installAt(t, nextVersion, grownStorage)
			require.NoError(t, err)
		}},
		{"an instance that cannot open", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			r.guest.openErr = errors.New("no memory left")
			require.Error(t, r.callTimes(t, 1))
			require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
		}},
		{"a migration whose instance cannot open", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
			r.guest.openErr = errors.New("no memory left")
			require.Error(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
		}},
		{"a shutdown", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, 1))
			require.NoError(t, r.ext.Process.Shutdown(context.Background()))
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)

			tt.run(t, r)

			compiled, closed := r.guest.modules()
			require.Positive(t, compiled)
			require.Equal(t, compiled, closed)
		})
	}
}

func withGitProcess(
	manifest string,
) string {
	return strings.NewReplacer(
		"name: Demo", "name: Git",
		"net: [example.org]", "net: [example.org]\n  - process: { git: { program: git, env: [] } }",
	).Replace(manifest)
}

func (r *rig) cutsABranch(
	t *testing.T,
) func(ctx context.Context) {
	t.Helper()
	return func(ctx context.Context) {
		imports := r.guest.hosts[len(r.guest.hosts)-1]
		started, err := imports.Operations.Start(ctx, "git.worktree-add", "job", nil, nil)
		require.NoError(t, err)
		require.False(t, started.Failed, "%v", started.Err)
		ran, err := imports.Process.Run(ctx, witprocess.Command{Template: "git"})
		require.NoError(t, err)
		require.True(t, ran.Failed)
		if ctx.Err() != nil {
			r.guest.failure = &crash.Error{Action: "action", Cause: ctx.Err()}
			return
		}
		ended, err := started.Ok.Finish(ctx, witoperations.OutcomeFailed{Value: "needs approval"})
		require.NoError(t, err)
		require.False(t, ended.Failed, "%v", ended.Err)
	}
}

func TestARevokedProcessGrantEndsAnUntracedBranchCut(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, demoVersion, withGitProcess)
	require.NoError(t, r.ext.Grant.Revoke(t.Context(), "git:process:git", decision()))
	r.guest.within = r.cutsABranch(t)

	_, err := r.ext.Action.Prepare(t.Context(), gitID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")

	require.Equal(t, problem.NeedsApproval, problem.CodeOf(err))
	require.Equal(t, map[string]problem.Problem{"op-1": {Code: problem.NeedsApproval, Message: "Git needs approval in Settings › Extensions", Extension: "git"}}, r.lease.reasons())
	require.Empty(t, r.finish.reasonOf("op-1"))
}

func TestAKillForAMissingApprovalIsNotACrashAndACrashKeepsItsStackToItself(t *testing.T) {
	stack := errors.New("wasm error: unreachable\nwasm stack trace:\n\tmain.action()")
	r := newRig(t)
	r.turnOn(t)

	r.guest.failure = &crash.Error{Action: "action", Cause: errors.Join(stack, verdict.Unapproved{Reason: "needs approval: process:git"})}
	unapproved := r.callTimes(t, 1)
	r.guest.failure = &crash.Error{Action: "action", Cause: stack}
	trapped := r.callTimes(t, 1)

	status, err := r.ext.Registry.Status(demoID)
	require.NoError(t, err)
	require.Equal(t, problem.NeedsApproval, problem.CodeOf(unapproved))
	require.Equal(t, "Demo needs approval in Settings › Extensions", problem.Of(unapproved).Message)
	require.NotContains(t, trapped.Error(), "wasm stack trace")
	require.Contains(t, trapped.Error(), "Demo could not finish this request: trapped")
	require.Equal(t, uint64(1), status.Crashes)
}

func TestSchedule_FiresWhenTheGivenClockReachesItsInterval(t *testing.T) {
	r := newRig(t)
	given := newFakeClock()
	r.ports.Clock = given
	r.restart(t, nil)
	r.turnOn(t)
	delivered := make(chan struct{}, 1)
	r.guest.during = func() { delivered <- struct{}{} }
	r.ext.Space.SpaceOpened(spaceOne)
	given.awaitArmed(t, time.Minute)

	given.advance(time.Minute - time.Second)
	require.True(t, given.waitingFor(time.Second), "it fired before its interval")
	given.advance(time.Second)

	select {
	case <-delivered:
	case <-t.Context().Done():
		require.FailNow(t, "the schedule never fired")
	}
	fired := r.guest.called("on-event")
	require.Len(t, fired, 1)
	require.Equal(t, "timer:poll", fired[0].args[1])
}

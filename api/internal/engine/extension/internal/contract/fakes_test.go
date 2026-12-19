package contract_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type fakeInstance struct {
	Calls   []recordedCall
	Results []any
	Err     error
	Inspect func(Ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{Export: export, Args: args}
	call.Bound, call.WasBound = bound.Bound(ctx)
	call.Deadline, call.HasLimit = ctx.Deadline()
	f.Calls = append(f.Calls, call)
	if f.Inspect != nil {
		f.Inspect(ctx)
	}
	return f.Results, f.Err
}

func (f *fakeInstance) Usage() runtime.Usage { return runtime.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

type recordedCall struct {
	Export   string
	Args     []any
	Bound    model.Context
	WasBound bool
	Deadline time.Time
	HasLimit bool
}

type allocateCall struct {
	Hint    string
	RetryOf model.FolderKey
}

const Allocated = "/home/u/.crowbar/spaces/space-1/git/feat.1"

const CallKey domain.IdempotencyKey = "call-1"

const GitOwner domain.ExtensionID = "git"

type ignoreCall struct {
	Key      model.FolderKey
	Patterns []string
}

type moveCall struct {
	Thread domain.ThreadID
	Key    model.FolderKey
}

func NewWorld() *worldFake {
	return &worldFake{
		Spaces:         []space.Space{{ID: SpaceID, Name: "Work", Root: SpaceRoot}},
		Resolves:       map[string]string{"/": "/", SpaceRoot: SpaceRoot},
		AllocatedDirs:  map[string]bool{Allocated: true},
		Granted:        map[string]bool{},
		CreatedThreads: map[domain.ThreadID]bool{},
		CreatedFolders: map[model.FolderKey]bool{},
		Keyed:          NewContract().KeyedWrites(CallKey),
	}
}

const SpaceID = "space-1"

func NewSpaceReader(
	world *worldFake,
) spaceReader {
	return spaceReader{world: world}
}

type spaceReader struct{ world *worldFake }

func (r spaceReader) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.world.Get(ctx, id)
}

func (r spaceReader) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	return r.world.ListSpaces(ctx)
}

const SpaceRoot = "/work"

func NewThreadReader(
	world *worldFake,
) threadReader {
	return threadReader{world: world}
}

type threadReader struct{ world *worldFake }

func (r threadReader) Get(
	_ context.Context,
	id domain.ThreadID,
) (
	threadview.ThreadInfo,
	error,
) {
	return threadview.ThreadInfo{ID: id}, nil
}

func (r threadReader) List(
	ctx context.Context,
	owner domain.ExtensionID,
	space string,
	key model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return r.world.ListThreads(ctx, owner, space, key)
}

type worldFake struct {
	Folders        []folder.Folder
	ListErr        error
	Upserts        []model.FolderSpec
	UpsertRevs     []uint64
	UpsertErr      error
	Removes        []model.FolderKey
	RemoveErr      error
	Ignores        []ignoreCall
	IgnoreErr      error
	Icons          [][]byte
	IconErr        error
	Allocations    []allocateCall
	AllocateErr    error
	Threads        []threadview.ThreadInfo
	Moves          []moveCall
	MoveErr        error
	Spaces         []space.Space
	SpaceErr       error
	Resolves       map[string]string
	AllocatedDirs  map[string]bool
	Granted        map[string]bool
	Operation      string
	Prepare        bool
	CreatedThreads map[domain.ThreadID]bool
	CreatedFolders map[model.FolderKey]bool
	Recorded       []model.FolderKey
	Keyed          keyed.Writes
}

func (w *worldFake) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return w.Folders, w.ListErr
}

func (w *worldFake) Upsert(
	_ context.Context,
	_ domain.ExtensionID,
	spec model.FolderSpec,
	expectedRev uint64,
) (
	folder.Folder,
	error,
) {
	w.Upserts = append(w.Upserts, spec)
	w.UpsertRevs = append(w.UpsertRevs, expectedRev)
	written := folder.Restore(folder.Folder{
		ID: "id-" + string(spec.Key), Space: spec.SpaceID, OwnerKey: string(spec.Key), Path: spec.Path,
		Style: spec.Style, State: spec.State, Rev: expectedRev + 1,
	}, folder.ExtensionOwner(GitOwner), spec.ForThread)
	for _, parent := range w.Folders {
		if model.FolderKey(parent.OwnerKey) == spec.Parent {
			written.Parent = parent.ID
		}
	}
	return written, w.UpsertErr
}

func (w *worldFake) Remove(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	key model.FolderKey,
) error {
	w.Removes = append(w.Removes, key)
	return w.RemoveErr
}

func (w *worldFake) SetIgnorePatterns(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	key model.FolderKey,
	patterns []string,
) error {
	w.Ignores = append(w.Ignores, ignoreCall{Key: key, Patterns: patterns})
	return w.IgnoreErr
}

func (w *worldFake) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	w.Icons = append(w.Icons, image)
	return "image:abc", w.IconErr
}

func (w *worldFake) AllocatePath(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	hint string,
	retryOf model.FolderKey,
) (
	string,
	error,
) {
	w.Allocations = append(w.Allocations, allocateCall{Hint: hint, RetryOf: retryOf})
	return Allocated, w.AllocateErr
}

func (w *worldFake) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	for _, one := range w.Spaces {
		if one.ID == id {
			return one, w.SpaceErr
		}
	}
	return space.Space{}, fault.NotFound{What: "space " + id}
}

func (w *worldFake) ListSpaces(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return w.Spaces, w.SpaceErr
}

func (w *worldFake) ListThreads(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return w.Threads, nil
}

func (w *worldFake) Move(
	_ context.Context,
	_ domain.ExtensionID,
	id domain.ThreadID,
	key model.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	w.Moves = append(w.Moves, moveCall{Thread: id, Key: key})
	return w.MoveErr
}

func (w *worldFake) EvalSymlinks(
	path string,
) (
	string,
	error,
) {
	resolved, found := w.Resolves[path]
	if !found {
		return "", fs.ErrNotExist
	}
	return resolved, nil
}

func (w *worldFake) Exists(
	path string,
) bool {
	_, found := w.Resolves[path]
	return found
}

func (w *worldFake) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	path string,
) (
	bool,
	error,
) {
	return w.AllocatedDirs[path], nil
}

func (w *worldFake) CoversPath(
	_ context.Context,
	_ domain.ExtensionID,
	path string,
) bool {
	return w.Granted[path]
}

func (w *worldFake) Writes(
	_ context.Context,
) keyed.Writes {
	return w.Keyed
}

func (w *worldFake) OpenOperation(
	_ context.Context,
) string {
	return w.Operation
}

func (w *worldFake) InPrepare(
	_ context.Context,
) bool {
	return w.Prepare
}

func (w *worldFake) CreatedThread(
	_ context.Context,
	id domain.ThreadID,
) bool {
	return w.CreatedThreads[id]
}

func (w *worldFake) CreatedFolder(
	_ context.Context,
	key model.FolderKey,
) bool {
	return w.CreatedFolders[key]
}

func (w *worldFake) RecordFolder(
	_ context.Context,
	key model.FolderKey,
) {
	w.Recorded = append(w.Recorded, key)
}

func (w *worldFake) Api() folderhost.Folders {
	return w.ApiWithPaths(w)
}

func (w *worldFake) ApiWithPaths(
	paths ownership.Paths,
) folderhost.Folders {
	return folderhost.New(GitOwner, folderport.Ports{
		Lister: w, Writer: w, Ignore: w, Icons: w, Allocator: w,
		Threads: NewThreadReader(w), Mover: w, Spaces: NewSpaceReader(w),
		Paths: paths, Allocations: w, Grants: w, Call: w, Creations: w,
	})
}

func (w *worldFake) Ctx(
	t *testing.T,
	origin domain.Origin,
	edit func(*model.Context),
) context.Context {
	t.Helper()
	built := model.Context{SpaceID: SpaceID, SpaceRoot: SpaceRoot, Origin: origin, IdempotencyKey: CallKey}
	if edit != nil {
		edit(&built)
	}
	return bound.Bind(context.Background(), built)
}

func (w *worldFake) UserCtx(
	t *testing.T,
) context.Context {
	t.Helper()
	return w.Ctx(t, domain.UserOrigin(), nil)
}

func (w *worldFake) Arrange(
	edits ...func(*worldFake),
) *worldFake {
	for _, edit := range edits {
		edit(w)
	}
	return w
}

func Approved() interopport.Grants {
	return NewGrants(map[string]error{})
}

func NewDirectory(
	provisions []registry.Provision,
	listed map[domain.ExtensionID][]string,
) interopport.Directory {
	return fakeDirectory{Provisions: provisions, Listed: listed}
}

type fakeDirectory struct {
	Provisions []registry.Provision
	Listed     map[domain.ExtensionID][]string
}

func (d fakeDirectory) Route(
	requested string,
) (
	registry.Provision,
	error,
) {
	for _, provision := range d.Provisions {
		if provision.Interface+"@"+provision.Version != requested {
			continue
		}
		if !provision.Available {
			return registry.Provision{}, fault.Unavailable{Reason: string(provision.Provider) + " is off"}
		}
		return provision, nil
	}
	return registry.Provision{}, fault.NotFound{What: requested}
}

func (d fakeDirectory) Uses(
	id domain.ExtensionID,
) []string {
	return d.Listed[id]
}

func (d fakeDirectory) Catalogue() registry.Catalogue {
	return registry.Catalogue{Interfaces: d.Provisions}
}

func NewGrants(
	verdicts map[string]error,
) interopport.Grants {
	return fakeGrants{Verdicts: verdicts}
}

type fakeGrants struct {
	Verdicts map[string]error
}

func (g fakeGrants) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	return g.Verdicts[string(capability)]
}

type providers interface {
	interopport.Providers
	Served() []servedCall
}

func NewProviders(
	result string,
	err error,
) providers {
	return &fakeProviders{result: result, err: err}
}

type fakeProviders struct {
	result string
	err    error
	served []servedCall
}

func (p *fakeProviders) Served() []servedCall {
	return p.served
}

func (p *fakeProviders) Serve(
	_ context.Context,
	provider domain.ExtensionID,
	lane interopport.Lane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain scope.Chain,
) (
	result string,
	err error,
) {
	p.served = append(p.served, servedCall{provider, lane, iface, function, args, built, chain})
	return p.result, p.err
}

const Forge = "crowbar:forge/hosting"

func ForgeDirectory() interopport.Directory {
	return NewDirectory(
		[]registry.Provision{ForgeProvision()},
		map[domain.ExtensionID][]string{"deploy": {Forge + "@1.2.0"}},
	)
}

func ForgeProvision() registry.Provision {
	return registry.Provision{
		Interface: Forge,
		Version:   "1.2.0",
		Provider:  "git",
		Available: true,
		Functions: []registry.Function{{Name: "pull-request-for"}},
		Events:    []registry.Event{{Name: "forge.pr-changed"}},
	}
}

type servedCall struct {
	Provider domain.ExtensionID
	Lane     interopport.Lane
	Iface    string
	Function string
	Args     string
	Built    model.Context
	Chain    scope.Chain
}

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func NewFixedClock(
	at time.Time,
) fixedClock {
	return fixedClock{at: at}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func NewContract() contract.Contract {
	return contract.New(NewFixedClock(Epoch()), NewMemoryLedger())
}

func SampleCall() scope.Call {
	return scope.Call{
		Scope: scope.Scope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}

type memoryLedger struct {
	Entries map[keyed.Key]remembered
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.Entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.Args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.Result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.Entries[key] = remembered{Args: args, Result: result}
	return nil
}

func NewMemoryLedger() *memoryLedger {
	return &memoryLedger{Entries: map[keyed.Key]remembered{}}
}

type remembered struct {
	Args   []byte
	Result []byte
}

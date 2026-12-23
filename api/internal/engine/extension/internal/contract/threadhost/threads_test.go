package threadhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"testing"
	"time"

	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	rigThread    thread.ID = "thread-9"
	rigOther     thread.ID = "thread-8"
	rigMinted    thread.ID = "thread-new"
	rigFolderKey           = "wt:/a"
	rigUserDir             = "user-dir"
)

type rigMove struct {
	thread        thread.ID
	key           model.FolderKey
	prepare       string
	prepareValues json.RawMessage
}

type rigFolders struct{ rig *threadsRig }

type threadsRig struct {
	ledger      keyed.Ledger
	folders     []folder.Folder
	held        map[model.FolderKey][]threadview.ThreadInfo
	infos       map[thread.ID]threadview.ThreadInfo
	created     map[thread.ID]bool
	handoffs    map[thread.ID]bool
	depths      map[thread.ID]int
	carried     map[thread.ID]int
	made        []threadview.ThreadSpec
	posts       []string
	moves       []rigMove
	deletes     []thread.ID
	failure     error
	listFailure error
	grants      map[string]error
	writes      keyed.Writer
}

func newThreadsRig() *threadsRig {
	return &threadsRig{
		ledger:   newMemoryLedger(),
		folders:  []folder.Folder{storedFolder(rigFolderKey, "/a", folder.Ready(), "")},
		held:     map[model.FolderKey][]threadview.ThreadInfo{},
		infos:    map[thread.ID]threadview.ThreadInfo{},
		created:  map[thread.ID]bool{},
		handoffs: map[thread.ID]bool{},
		depths:   map[thread.ID]int{},
		carried:  map[thread.ID]int{},
		grants:   map[string]error{"agents:start": nil},
	}
}

func (r rigFolders) List(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return r.rig.folders, r.rig.listFailure
}

func (r *threadsRig) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.ThreadInfo,
	error,
) {
	info, found := r.infos[id]
	if !found {
		return threadview.ThreadInfo{}, fault.NotFound{What: "thread " + id.String()}
	}
	return info, nil
}

func (r *threadsRig) List(
	_ context.Context,
	_ extension.ID,
	_ string,
	key model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return r.held[key], nil
}

func (r *threadsRig) Create(
	_ context.Context,
	_ extension.ID,
	spec threadview.ThreadSpec,
) (
	thread.ID,
	error,
) {
	r.made = append(r.made, spec)
	return rigMinted, r.failure
}

func (r *threadsRig) Post(
	_ context.Context,
	_ thread.ID,
	body string,
) error {
	r.posts = append(r.posts, body)
	return r.failure
}

func (r *threadsRig) Move(
	_ context.Context,
	_ extension.ID,
	id thread.ID,
	key model.FolderKey,
	prepare string,
	prepareValues json.RawMessage,
) error {
	r.moves = append(r.moves, rigMove{thread: id, key: key, prepare: prepare, prepareValues: prepareValues})
	return r.failure
}

func (r *threadsRig) Delete(
	_ context.Context,
	id thread.ID,
) error {
	r.deletes = append(r.deletes, id)
	return r.failure
}

func (r *threadsRig) Writes(
	_ context.Context,
) keyed.Writer {
	return r.writes
}

func (r *threadsRig) CreatedThread(
	_ context.Context,
	id thread.ID,
) bool {
	return r.created[id]
}

func (r *threadsRig) RecordThread(
	_ context.Context,
	id thread.ID,
) {
	r.created[id] = true
}

func (r *threadsRig) Depth(
	_ context.Context,
	threadID thread.ID,
) int {
	return r.depths[threadID]
}

func (r *threadsRig) Carry(
	_ context.Context,
	threadID thread.ID,
	depth int,
) {
	r.carried[threadID] = depth
}

func (r *threadsRig) Names(
	_ context.Context,
	_ extension.ID,
	threadID thread.ID,
) bool {
	return r.handoffs[threadID]
}

func (r *threadsRig) api() witthreads.Host {
	r.writes = keyed.New(r.ledger, callKey)
	gate := processgate.NewGate(gitOwner, grantBook(r.grants), &failedCalls{}, func(extension.ID) {})
	return threadhost.New(gitOwner, gate, threadport.ThreadsPorts{
		Lister: rigFolders{rig: r}, Reader: r, Creator: r, Poster: r, Mover: r, Deleter: r,
		Call: r, Creations: r, Chain: r, Handoffs: r,
	})
}

func (r *threadsRig) ctx(
	source event.Origin,
	threadID thread.ID,
) context.Context {
	built := model.Context{SpaceID: spaceID, Origin: source, ThreadID: threadID, IdempotencyKey: callKey}
	return bound.Bind(context.Background(), built)
}

func (r *threadsRig) hold(
	key model.FolderKey,
	info threadview.ThreadInfo,
) {
	info.SpaceID = spaceID
	r.infos[info.ID] = info
	r.held[key] = append(r.held[key], info)
}

func (r *threadsRig) know(
	id thread.ID,
) {
	r.infos[id] = threadview.ThreadInfo{ID: id, SpaceID: spaceID}
}

func migrateOriginOf(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindEvent, "migrate")
}

func pageOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindPage, "panel")
}

func wantRefused(
	reason string,
) wittypes.Error {
	return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
}

func failedWith[O any](
	t *testing.T,
	result witabi.Result[O, wittypes.Error],
) wittypes.Error {
	t.Helper()
	require.True(t, result.Failed, "the call should have failed")
	return result.Err
}

type testThreadsNeedACallContextCase struct {
	name   string
	grants map[string]error
	want   wittypes.Error
}

func TestThreadsNeedACallContext(t *testing.T) {
	rig := newThreadsRig()

	result, err := rig.api().Get(context.Background(), string(rigThread))

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFailed{Value: "the call has no context"}, failedWith(t, result))
}

func TestThreadsAreAnImportsMember(t *testing.T) {
	rig := newThreadsRig()

	imports := wit.Imports{Threads: rig.api()}

	require.NotNil(t, imports.Threads)
}

func TestThreadsGateOnAgentsStart(t *testing.T) {
	tests := []testThreadsNeedACallContextCase{
		{name: "not in the manifest", grants: map[string]error{}, want: wantRefused("not in manifest")},
		{
			name:   "needs approval",
			grants: map[string]error{"agents:start": needsApproval("agents:start")},
			want:   wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: "agents:start"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsNeedACallContextCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.grants = tt.grants
	api := rig.api()
	ctx := rig.ctx(event.UserOrigin(), "")

	created, _ := api.Create(ctx, wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey})
	posted, _ := api.Post(ctx, string(rigThread), "hi")
	moved, _ := api.Move(ctx, string(rigThread), rigFolderKey, nil, nil)
	deleted, _ := api.Delete(ctx, string(rigThread))

	require.Equal(t, tt.want, failedWith(t, created))
	require.Equal(t, tt.want, failedWith(t, posted))
	require.Equal(t, tt.want, failedWith(t, moved))
	require.Equal(t, tt.want, failedWith(t, deleted))
	require.Empty(t, rig.made)
}

func userOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return event.UserOrigin()
}

const (
	gitOwner    extension.ID    = "git"
	spaceID                     = "space-1"
	spaceRoot                   = "/work"
	allocated                   = "/home/u/.crowbar/spaces/space-1/git/feat.1"
	callKey     idempotency.Key = "call-1"
	openedOp                    = "op-1"
	repoKey                     = "repo:/work/a"
	worktreeKey                 = "wt:/a"
	threadOne   thread.ID       = "thread-1"
	threadTwo   thread.ID       = "thread-2"
)

func agentOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindAgent, "claude")
}

func eventOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindEvent, "fs.changed")
}

func assertErr(
	text string,
) error {
	return plainError(text)
}

func ptr[T any](value T) *T { return &value }

func TestFoldersUpsertWritesTheSpec(t *testing.T) {
	w := newWorld()
	spec := readySpec(repoKey, "/work/a")

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, repoKey, result.Ok.Spec.Key)
	require.Equal(t, []model.FolderKey{repoKey}, w.recorded)
	require.Equal(t, []uint64{0}, w.upsertRevs)
	require.Equal(t, style.Style{Font: style.FontText, TitleFrom: style.TitleFromLabel, Label: repoKey}, w.upserts[0].Style)
}

func newMemoryLedger() *memoryLedger {
	return &memoryLedger{entries: map[keyed.Key]remembered{}}
}

type memoryLedger struct {
	entries map[keyed.Key]remembered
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
	entry, ok := l.entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.entries[key] = remembered{args: args, result: result}
	return nil
}

type remembered struct {
	args   []byte
	result []byte
}

func storedFolder(
	key string,
	path string,
	state folder.State,
	forThread thread.ID,
) folder.Folder {
	return folder.Restore(folder.Folder{
		ID: "id-" + key, Space: spaceID, OwnerKey: key, Path: path, State: state, Rev: 3,
	}, folder.ExtensionOwner(gitOwner), forThread)
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refuse(notListed)}
	}
	return result
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	traceID trace.ID,
	cause error,
) error {
	f.traces = append(f.traces, traceID)
	f.reasons = append(f.reasons, cause.Error())
	return f.err
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	source, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return source
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.RequireApproval("git", capability)}
}

type plainError string

func (e plainError) Error() string { return string(e) }

func newWorld() *world {
	return &world{
		spaces:         []space.Space{{ID: spaceID, Name: "Work", Root: spaceRoot}},
		resolves:       map[string]string{"/": "/", spaceRoot: spaceRoot},
		allocatedDirs:  map[string]bool{allocated: true},
		granted:        map[string]bool{},
		createdThreads: map[thread.ID]bool{},
		createdFolders: map[model.FolderKey]bool{},
		writes:         keyed.New(newMemoryLedger(), callKey),
	}
}

type world struct {
	folders        []folder.Folder
	listErr        error
	upserts        []model.FolderSpec
	upsertRevs     []uint64
	upsertErr      error
	removes        []model.FolderKey
	removeErr      error
	ignores        []ignoreCall
	ignoreErr      error
	icons          [][]byte
	iconErr        error
	allocations    []allocateCall
	allocateErr    error
	threads        []threadview.ThreadInfo
	moves          []moveCall
	moveErr        error
	spaces         []space.Space
	spaceErr       error
	resolves       map[string]string
	allocatedDirs  map[string]bool
	granted        map[string]bool
	operation      string
	prepare        bool
	createdThreads map[thread.ID]bool
	createdFolders map[model.FolderKey]bool
	recorded       []model.FolderKey
	writes         keyed.Writer
}

func (w *world) List(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return w.folders, w.listErr
}

func (w *world) Upsert(
	_ context.Context,
	_ extension.ID,
	spec model.FolderSpec,
	expectedRev uint64,
) (
	folder.Folder,
	error,
) {
	w.upserts = append(w.upserts, spec)
	w.upsertRevs = append(w.upsertRevs, expectedRev)
	written := folder.Restore(folder.Folder{
		ID: "id-" + string(spec.Key), Space: spec.SpaceID, OwnerKey: string(spec.Key), Path: spec.Path,
		Style: spec.Style, State: spec.State, Rev: expectedRev + 1,
	}, folder.ExtensionOwner(gitOwner), spec.ForThread)
	for _, parent := range w.folders {
		if model.FolderKey(parent.OwnerKey) == spec.Parent {
			written.Parent = parent.ID
		}
	}
	return written, w.upsertErr
}

func (w *world) Remove(
	_ context.Context,
	_ extension.ID,
	_ string,
	key model.FolderKey,
) error {
	w.removes = append(w.removes, key)
	return w.removeErr
}

func (w *world) SetIgnorePatterns(
	_ context.Context,
	_ extension.ID,
	_ string,
	key model.FolderKey,
	patterns []string,
) error {
	w.ignores = append(w.ignores, ignoreCall{key: key, patterns: patterns})
	return w.ignoreErr
}

func (w *world) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	w.icons = append(w.icons, image)
	return "image:abc", w.iconErr
}

func (w *world) AllocatePath(
	_ context.Context,
	_ extension.ID,
	_ string,
	hint string,
	retryOf model.FolderKey,
) (
	string,
	error,
) {
	w.allocations = append(w.allocations, allocateCall{hint: hint, retryOf: retryOf})
	return allocated, w.allocateErr
}

func (w *world) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	for _, one := range w.spaces {
		if one.ID == id {
			return one, w.spaceErr
		}
	}
	return space.Space{}, fault.NotFound{What: "space " + id}
}

func (w *world) ListSpaces(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return w.spaces, w.spaceErr
}

func (w *world) ListThreads(
	_ context.Context,
	_ extension.ID,
	_ string,
	_ model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return w.threads, nil
}

func (w *world) Move(
	_ context.Context,
	_ extension.ID,
	id thread.ID,
	key model.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	w.moves = append(w.moves, moveCall{thread: id, key: key})
	return w.moveErr
}

func (w *world) Readlink(
	string,
) (
	string,
	error,
) {
	return "", fs.ErrNotExist
}

func (w *world) EvalSymlinks(
	path string,
) (
	string,
	error,
) {
	resolved, found := w.resolves[path]
	if !found {
		return "", fs.ErrNotExist
	}
	return resolved, nil
}

func (w *world) Exists(
	path string,
) bool {
	_, found := w.resolves[path]
	return found
}

func (w *world) Allocated(
	_ context.Context,
	_ extension.ID,
	_ string,
	path string,
) (
	bool,
	error,
) {
	return w.allocatedDirs[path], nil
}

func (w *world) Covers(
	_ context.Context,
	_ extension.ID,
	_ string,
	path string,
) (
	bool,
	error,
) {
	return w.granted[path] || w.allocatedDirs[path], nil
}

func (w *world) Writes(
	_ context.Context,
) keyed.Writer {
	return w.writes
}

func (w *world) OpenOperation(
	_ context.Context,
) string {
	return w.operation
}

func (w *world) InPrepare(
	_ context.Context,
) bool {
	return w.prepare
}

func (w *world) CreatedThread(
	_ context.Context,
	id thread.ID,
) bool {
	return w.createdThreads[id]
}

func (w *world) CreatedFolder(
	_ context.Context,
	key model.FolderKey,
) bool {
	return w.createdFolders[key]
}

func (w *world) RecordFolder(
	_ context.Context,
	key model.FolderKey,
) {
	w.recorded = append(w.recorded, key)
}

func (w *world) api() witfolders.Host {
	return w.apiWithPaths(w)
}

func (w *world) apiWithPaths(
	paths folderport.FoldersPaths,
) witfolders.Host {
	return folderhost.New(gitOwner, folderport.FoldersPorts{
		Lister: w, Writer: w, Ignore: w, Icons: w, Allocator: w,
		Threads: threadReader{world: w}, Mover: w, Spaces: spaceReader{world: w},
		Paths: paths, Allocations: w, Cover: w, Call: w, Creations: w,
	})
}

func (w *world) ctx(
	t *testing.T,
	source event.Origin,
	edit func(*model.Context),
) context.Context {
	t.Helper()
	built := model.Context{SpaceID: spaceID, SpaceRoot: spaceRoot, Origin: source, IdempotencyKey: callKey}
	if edit != nil {
		edit(&built)
	}
	return bound.Bind(context.Background(), built)
}

func (w *world) userCtx(
	t *testing.T,
) context.Context {
	t.Helper()
	return w.ctx(t, event.UserOrigin(), nil)
}

type ignoreCall struct {
	key      model.FolderKey
	patterns []string
}

type allocateCall struct {
	hint    string
	retryOf model.FolderKey
}

type moveCall struct {
	thread thread.ID
	key    model.FolderKey
}

func readySpec(
	key string,
	path string,
) wittypes.FolderSpec {
	return wittypes.FolderSpec{
		SpaceId: spaceID, Key: key, Path: &path,
		Style: wittypes.Style{Font: wittypes.FontText, TitleFrom: wittypes.TitleFromLabel, Label: key},
		State: wittypes.FolderStateReady{},
	}
}

const (
	importOwner  extension.ID = "ext-a"
	importTrace  trace.ID     = "trace-1"
	shortWait                 = 50 * time.Millisecond
	notListed                 = "not in manifest"
	shellProgram              = "sh"
)

type threadReader struct{ world *world }

func (r threadReader) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.ThreadInfo,
	error,
) {
	return threadview.ThreadInfo{ID: id}, nil
}

func (r threadReader) List(
	ctx context.Context,
	owner extension.ID,
	workspace string,
	key model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return r.world.ListThreads(ctx, owner, workspace, key)
}

type spaceReader struct{ world *world }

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

func (r rigFolders) ByKey(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := r.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (r rigFolders) ByID(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := r.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (w *world) ByKey(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := w.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (w *world) ByID(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := w.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.ID == id {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

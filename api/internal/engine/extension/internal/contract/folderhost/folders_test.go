package folderhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"testing"

	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	gitOwner    extension.ID    = "git"
	spaceID                     = "space-1"
	spaceRoot                   = "/work"
	crowbarHome                 = "/home/u/.crowbar"
	allocated                   = crowbarHome + "/spaces/space-1/git/feat.1"
	callKey     idempotency.Key = "call-1"
	openedOp                    = "op-1"
	repoKey                     = "repo:/work/a"
	worktreeKey                 = "wt:/a"
	threadOne   thread.ID       = "thread-1"
	threadTwo   thread.ID       = "thread-2"
)

type moveCall struct {
	thread thread.ID
	key    model.FolderKey
}

type ignoreCall struct {
	key      model.FolderKey
	patterns []string
}

type allocateCall struct {
	hint    string
	retryOf model.FolderKey
}

type world struct {
	links          map[string]string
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
	moved          func()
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
	if w.moved != nil {
		w.moved()
	}
	return w.moveErr
}

func (w *world) Readlink(
	path string,
) (
	string,
	error,
) {
	target, found := w.links[path]
	if !found {
		return "", fs.ErrNotExist
	}
	return target, nil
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
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	path string,
) (
	bool,
	error,
) {
	allocated, err := ownership.Allocated(ctx, w, w, crowbarHome, owner, spaceID, path)
	return allocated || w.granted[path], err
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

func (w *world) api() witfolders.Host {
	return w.apiWithPaths(w)
}

func (w *world) apiWithPaths(
	paths folderport.FoldersPaths,
) witfolders.Host {
	return folderhost.New(gitOwner, folderport.FoldersPorts{
		Lister: w, Writer: w, Ignore: w, Icons: w, Allocator: w,
		Threads: threadReader{world: w}, Mover: w, Spaces: spaceReader{world: w},
		Paths: paths, Allocations: w, CrowbarHome: crowbarHome, Cover: w, Call: w, Creations: w,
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

func wiredError(
	t *testing.T,
	err wittypes.Error,
) wittypes.Error {
	t.Helper()
	require.NotNil(t, err, "the call should have failed")
	return err
}

func (w *world) arrange(
	edits ...func(*world),
) *world {
	for _, edit := range edits {
		edit(w)
	}
	return w
}

func withFolders(
	stored ...folder.Folder,
) func(*world) {
	return func(w *world) { w.folders = stored }
}

func withThreads(
	held ...threadview.ThreadInfo,
) func(*world) {
	return func(w *world) { w.threads = held }
}

func withResolves(
	resolves map[string]string,
) func(*world) {
	return func(w *world) { maps.Copy(w.resolves, resolves) }
}

func withLinks(
	links map[string]string,
) func(*world) {
	return func(w *world) { w.links = links }
}

func withAllocated(
	path string,
) func(*world) {
	return func(w *world) { w.allocatedDirs[path] = true }
}

func withGranted(
	path string,
) func(*world) {
	return func(w *world) { w.granted[path] = true }
}

func withOpenOperation() func(*world) {
	return func(w *world) { w.operation = openedOp }
}

func withPrepare(
	created model.FolderKey,
) func(*world) {
	return func(w *world) {
		w.prepare = true
		w.createdFolders[created] = true
	}
}

func withCreatedThread(
	id thread.ID,
) func(*world) {
	return func(w *world) { w.createdThreads[id] = true }
}

func TestFoldersAreAnImportsMember(t *testing.T) {
	w := newWorld()

	imports := wit.Imports{Folders: w.api(), Spaces: spacehost.New(spaceReader{world: w})}

	require.NotNil(t, imports.Folders)
	require.NotNil(t, imports.Spaces)
}

func TestFoldersNeedACallContext(t *testing.T) {
	w := newWorld()

	result, err := w.api().Remove(context.Background(), spaceID, repoKey)

	require.NoError(t, err)
	require.IsType(t, wittypes.ErrorFailed{}, wiredError(t, result.Err))
}

func userOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return event.UserOrigin()
}

func eventOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindEvent, "fs.changed")
}

func agentOrigin(
	t *testing.T,
) event.Origin {
	t.Helper()
	return mustOrigin(t, event.OriginKindAgent, "claude")
}

type plainError string

func (e plainError) Error() string { return string(e) }

func assertErr(
	text string,
) error {
	return plainError(text)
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

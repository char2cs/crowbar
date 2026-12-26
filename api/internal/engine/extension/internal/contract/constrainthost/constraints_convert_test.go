package constrainthost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"testing"

	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestConstraintsConvertEveryOpAndEffect(t *testing.T) {
	tests := []struct {
		name string
		rule wittypes.Constraint
		want constraint.Rule
	}{
		{
			name: "move deny",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "file-write deny",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpFileWrite, Effect: wittypes.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "move run with then",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectRun, Reason: "r", Then: ptr("act")},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Run, Reason: "r", Then: "act"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "wt-1"}, []wittypes.Constraint{tt.rule})
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, []constraint.Rule{tt.want}, rig.store.rules["git/wt-1"])
		})
	}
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

func callContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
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

const owner extension.ID = "git"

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

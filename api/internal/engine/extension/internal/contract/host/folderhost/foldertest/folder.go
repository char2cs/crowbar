package foldertest

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func AgentOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return scopetest.MustOrigin(t, domain.OriginKindAgent, "claude")
}

type AllocateCall struct {
	Hint    string
	RetryOf model.FolderKey
}

const Allocated = "/home/u/.crowbar/spaces/space-1/git/feat.1"

func AssertErr(
	text string,
) error {
	return PlainError(text)
}

const CallKey domain.IdempotencyKey = "call-1"

func EventOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return scopetest.MustOrigin(t, domain.OriginKindEvent, "fs.changed")
}

const GitOwner domain.ExtensionID = "git"

type ignoreCall struct {
	Key      model.FolderKey
	Patterns []string
}

type MoveCall struct {
	Thread domain.ThreadID
	Key    model.FolderKey
}

func NewWorld() *World {
	return &World{
		Spaces:         []space.Space{{ID: SpaceID, Name: "Work", Root: SpaceRoot}},
		Resolves:       map[string]string{"/": "/", SpaceRoot: SpaceRoot},
		AllocatedDirs:  map[string]bool{Allocated: true},
		Granted:        map[string]bool{},
		CreatedThreads: map[domain.ThreadID]bool{},
		CreatedFolders: map[model.FolderKey]bool{},
		Keyed:          scopetest.NewContract().KeyedWrites(CallKey),
	}
}

const OpenedOp = "op-1"

type PlainError string

func (e PlainError) Error() string { return string(e) }

func ReadySpec(
	key string,
	path string,
) runtime.FolderSpec {
	return runtime.FolderSpec{
		SpaceId: SpaceID, Key: key, Path: &path,
		Style: runtime.Style{Font: runtime.FontText, TitleFrom: runtime.TitleFromLabel, Label: key},
		State: runtime.FolderStateReady{},
	}
}

const RepoKey = "repo:/work/a"

const SpaceID = "space-1"

func NewSpaceReader(
	world *World,
) spaceReader {
	return spaceReader{World: world}
}

type spaceReader struct{ World *World }

func (r spaceReader) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.World.Get(ctx, id)
}

func (r spaceReader) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	return r.World.ListSpaces(ctx)
}

const SpaceRoot = "/work"

func StoredFolder(
	key string,
	path string,
	state folder.State,
	forThread domain.ThreadID,
) folder.Folder {
	return folder.Restore(folder.Folder{
		ID: "id-" + key, Space: SpaceID, OwnerKey: key, Path: path, State: state, Rev: 3,
	}, folder.ExtensionOwner(GitOwner), forThread)
}

const ThreadOne domain.ThreadID = "thread-1"

func NewThreadReader(
	world *World,
) threadReader {
	return threadReader{World: world}
}

type threadReader struct{ World *World }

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
	return r.World.ListThreads(ctx, owner, space, key)
}

const ThreadTwo domain.ThreadID = "thread-2"

func UserOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return domain.UserOrigin()
}

func WiredError(
	t *testing.T,
	err runtime.Error,
) runtime.Error {
	t.Helper()
	require.NotNil(t, err, "the call should have failed")
	return err
}

func WithOpenOperation() func(*World) {
	return func(w *World) { w.Operation = OpenedOp }
}

func WithResolves(
	resolves map[string]string,
) func(*World) {
	return func(w *World) { maps.Copy(w.Resolves, resolves) }
}

const WorktreeKey = "wt:/a"

type World struct {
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
	Allocations    []AllocateCall
	AllocateErr    error
	Threads        []threadview.ThreadInfo
	Moves          []MoveCall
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

func (w *World) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return w.Folders, w.ListErr
}

func (w *World) Upsert(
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

func (w *World) Remove(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	key model.FolderKey,
) error {
	w.Removes = append(w.Removes, key)
	return w.RemoveErr
}

func (w *World) SetIgnorePatterns(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	key model.FolderKey,
	patterns []string,
) error {
	w.Ignores = append(w.Ignores, ignoreCall{Key: key, Patterns: patterns})
	return w.IgnoreErr
}

func (w *World) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	w.Icons = append(w.Icons, image)
	return "image:abc", w.IconErr
}

func (w *World) AllocatePath(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	hint string,
	retryOf model.FolderKey,
) (
	string,
	error,
) {
	w.Allocations = append(w.Allocations, AllocateCall{Hint: hint, RetryOf: retryOf})
	return Allocated, w.AllocateErr
}

func (w *World) Get(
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

func (w *World) ListSpaces(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return w.Spaces, w.SpaceErr
}

func (w *World) ListThreads(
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

func (w *World) Move(
	_ context.Context,
	_ domain.ExtensionID,
	id domain.ThreadID,
	key model.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	w.Moves = append(w.Moves, MoveCall{Thread: id, Key: key})
	return w.MoveErr
}

func (w *World) EvalSymlinks(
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

func (w *World) Exists(
	path string,
) bool {
	_, found := w.Resolves[path]
	return found
}

func (w *World) Allocated(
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

func (w *World) CoversPath(
	_ context.Context,
	_ domain.ExtensionID,
	path string,
) bool {
	return w.Granted[path]
}

func (w *World) Writes(
	_ context.Context,
) keyed.Writes {
	return w.Keyed
}

func (w *World) OpenOperation(
	_ context.Context,
) string {
	return w.Operation
}

func (w *World) InPrepare(
	_ context.Context,
) bool {
	return w.Prepare
}

func (w *World) CreatedThread(
	_ context.Context,
	id domain.ThreadID,
) bool {
	return w.CreatedThreads[id]
}

func (w *World) CreatedFolder(
	_ context.Context,
	key model.FolderKey,
) bool {
	return w.CreatedFolders[key]
}

func (w *World) RecordFolder(
	_ context.Context,
	key model.FolderKey,
) {
	w.Recorded = append(w.Recorded, key)
}

func (w *World) Api() folderhost.Folders {
	return w.ApiWithPaths(w)
}

func (w *World) ApiWithPaths(
	paths ownership.Paths,
) folderhost.Folders {
	return folderhost.New(GitOwner, folderport.Ports{
		Lister: w, Writer: w, Ignore: w, Icons: w, Allocator: w,
		Threads: NewThreadReader(w), Mover: w, Spaces: NewSpaceReader(w),
		Paths: paths, Allocations: w, Grants: w, Call: w, Creations: w,
	})
}

func (w *World) Ctx(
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

func (w *World) UserCtx(
	t *testing.T,
) context.Context {
	t.Helper()
	return w.Ctx(t, domain.UserOrigin(), nil)
}

func (w *World) Arrange(
	edits ...func(*World),
) *World {
	for _, edit := range edits {
		edit(w)
	}
	return w
}

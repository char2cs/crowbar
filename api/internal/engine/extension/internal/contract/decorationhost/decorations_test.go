package decorationhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witdecorations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/decorations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type memoryDecorations struct {
	items   map[subject.Key][]stored.Item
	failure error
}

func (m *memoryDecorations) Get(
	_ context.Context,
	key subject.Key,
) (
	[]stored.Item,
	error,
) {
	return m.items[key], m.failure
}

func (m *memoryDecorations) Set(
	_ context.Context,
	key subject.Key,
	items []stored.Item,
) error {
	m.items[key] = items
	return m.failure
}

func (m *memoryDecorations) Clear(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.items, key)
	return m.failure
}

type declaredFake struct {
	panels   []string
	surfaces []string
	ids      []string
}

func (d *declaredFake) Owns(
	_ extension.ID,
	panel string,
) bool {
	return slices.Contains(d.panels, panel)
}

func (d *declaredFake) Draws(
	_ extension.ID,
	surface string,
) bool {
	return slices.Contains(d.surfaces, surface)
}

func (d *declaredFake) Names(
	_ extension.ID,
	id string,
) bool {
	return slices.Contains(d.ids, id)
}

type threadSpaces map[thread.ID]string

func (s threadSpaces) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.ThreadInfo,
	error,
) {
	held, found := s[id]
	if !found {
		return threadview.ThreadInfo{}, fault.NotFound{What: id.String()}
	}
	return threadview.ThreadInfo{ID: id, SpaceID: held}, nil
}

func (s threadSpaces) List(
	context.Context,
	extension.ID,
	string,
	model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return nil, nil
}

type decorationRig struct {
	store    *memoryDecorations
	folders  *memoryFolders
	cover    *fakeCover
	imports  witdecorations.Host
	declared *declaredFake
}

func newDecorationRig() (
	rig *decorationRig,
) {
	rig = &decorationRig{
		store: &memoryDecorations{items: map[subject.Key][]stored.Item{}},
		folders: &memoryFolders{owned: []folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}},
		cover: &fakeCover{paths: map[string]bool{"/src/crowbar": true}},
		declared: &declaredFake{
			panels:   []string{"changes"},
			surfaces: []string{"row.subtitle", "row.badges", "thread-header.chips", "thread.notices"},
			ids:      []string{"git.openReview"},
		},
	}
	rig.imports = decorationhost.New(owner, decorationhost.DecorationsPorts{
		Store:    rig.store,
		Folders:  rig.folders,
		Cover:    rig.cover,
		Declared: rig.declared,
		Threads:  threadSpaces{"t1": "space-9"},
	})
	return rig
}

func rowKey(
	kind subject.TargetKind,
	id string,
	surface string,
) subject.Key {
	return subject.Key{Owner: owner, Space: "space-1", Target: subject.Target{Kind: kind, ID: id}, Surface: surface}
}

func subtitle(
	text string,
) wittypes.Decoration {
	return wittypes.DecorationSubtitle{Value: wittypes.Subtitle{Segments: []wittypes.Segment{{Text: text, Tone: wittypes.ToneMuted}}, Priority: 3}}
}

func TestDecorationsSetThenGetRoundTripsEveryKind(t *testing.T) {
	tests := []struct {
		name    string
		target  wittypes.Target
		surface string
		items   []wittypes.Decoration
	}{
		{name: "subtitle", target: wittypes.TargetFolder{Value: "repo-1"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("main")}},
		{name: "badge", target: wittypes.TargetFolder{Value: "repo-1"}, surface: "row.badges", items: []wittypes.Decoration{wittypes.DecorationBadge{Value: wittypes.Badge{Text: ptr("M"), Tone: wittypes.ToneWarning}}}},
		{name: "chip", target: wittypes.TargetThread{Value: "t1"}, surface: "thread-header.chips", items: []wittypes.Decoration{wittypes.DecorationChip{Value: wittypes.Chip{Icon: ptr("pr"), Segments: []wittypes.Segment{{Text: "+3"}}}}}},
		{name: "notice", target: wittypes.TargetThread{Value: "t1"}, surface: "thread.notices", items: []wittypes.Decoration{wittypes.DecorationNotice{Value: wittypes.Notice{Text: "Failed", Tone: wittypes.ToneNegative, Params: []witabi.Tuple2[string, string]{{F0: "branch", F1: "x"}}}}}},
		{name: "actions", target: wittypes.TargetSpace{Value: "space-1"}, surface: "space.actions", items: []wittypes.Decoration{wittypes.DecorationActions{Value: []wittypes.ActionState{{Id: "import", Enabled: true, Checked: ptr(false), Params: []witabi.Tuple2[string, string]{}}}}}},
		{name: "panel", target: wittypes.TargetPanel{Value: "changes"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			set, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)
			require.NoError(t, err)
			require.False(t, set.Failed, "%v", set.Err)
			got, err := rig.imports.Get(callContext(), tt.target, tt.surface)

			require.NoError(t, err)
			require.Equal(t, tt.items, got)
		})
	}
}

func TestDecorationsSetKeysByOwnerSpaceTargetAndSurface(t *testing.T) {
	rig := newDecorationRig()

	_, err := rig.imports.Set(callContext(), wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "space-1", F1: "/src/a.go"}}, "row.badges", []wittypes.Decoration{wittypes.DecorationBadge{Value: wittypes.Badge{Text: ptr("A")}}})

	require.NoError(t, err)
	require.Contains(t, rig.store.items, rowKey(subject.TargetFile, "/src/a.go", "row.badges"))
}

func TestDecorationsClear(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		failed bool
		left   int
	}{
		{name: "drops what was pushed", open: callContext, left: 0},
		{name: "outside a call it fails", open: context.Background, failed: true, left: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.store.items[rowKey(subject.TargetFolder, "repo-1", "row.subtitle")] = []stored.Item{{Kind: subject.KindSubtitle, Data: []byte(`{}`)}}

			result, err := rig.imports.Clear(tt.open(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.store.items, tt.left)
		})
	}
}

func TestDecorationsGetOfWhatCannotExistIsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		target wittypes.Target
	}{
		{name: "a file in another space", target: wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "other-space", F1: "/a"}}},
		{name: "nothing was pushed", target: wittypes.TargetFolder{Value: "repo-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newDecorationRig().imports.Get(callContext(), tt.target, "row.subtitle")

			require.NoError(t, err)
			require.Empty(t, got)
		})
	}
}

func TestDecorationsSurfaceStoreFailures(t *testing.T) {
	boom := errors.New("disk")
	rig := newDecorationRig()
	rig.store.failure = boom

	set, setErr := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle", []wittypes.Decoration{subtitle("x")})
	_, getErr := rig.imports.Get(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")
	cleared, clearErr := rig.imports.Clear(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")

	require.NoError(t, setErr)
	require.True(t, set.Failed)
	require.ErrorIs(t, getErr, boom)
	require.NoError(t, clearErr)
	require.True(t, cleared.Failed)
}

func TestDecorationsSetReportsTheStoreQuotaAsFull(t *testing.T) {
	rig := newDecorationRig()
	rig.store.failure = ceiling.ErrFull

	result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle", []wittypes.Decoration{subtitle("x")})

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFull{}, result.Err)
}

type memoryFolders struct {
	owned   []folder.Folder
	failure error
	asked   []string
}

func (m *memoryFolders) List(
	_ context.Context,
	owner extension.ID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	m.asked = append(m.asked, owner.String()+"@"+spaceID)
	return m.owned, m.failure
}

type fakeCover struct {
	paths   map[string]bool
	failure error
	asked   []string
}

func (f *fakeCover) Covers(
	_ context.Context,
	_ extension.ID,
	_ string,
	path string,
) (
	covered bool,
	err error,
) {
	f.asked = append(f.asked, path)
	return f.paths[path], f.failure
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

const owner extension.ID = "git"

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

func (m *memoryFolders) ByKey(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := m.List(ctx, owner, spaceID)
	for _, one := range listed {
		if one.OwnerKey == string(key) {
			return one, true, err
		}
	}
	return folder.Folder{}, false, err
}

func (m *memoryFolders) ByID(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	listed, err := m.List(ctx, owner, spaceID)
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

type spacelessCase struct {
	name   string
	origin event.Origin
	thread thread.ID
	failed bool
	space  string
}

func (tt spacelessCase) run(t *testing.T) {
	rig := newDecorationRig()
	ctx := bound.Bind(t.Context(), model.Context{Origin: tt.origin})
	notice := []wittypes.Decoration{wittypes.DecorationNotice{Value: wittypes.Notice{Text: "Moving", Tone: wittypes.ToneNeutral}}}

	set, err := rig.imports.Set(ctx, wittypes.TargetThread{Value: tt.thread.String()}, "thread.notices", notice)

	require.NoError(t, err)
	require.Equal(t, tt.failed, set.Failed, "%v", set.Err)
	if tt.failed {
		require.Empty(t, rig.store.items)
		return
	}
	want := subject.Key{Owner: owner, Space: tt.space, Target: subject.Target{Kind: subject.TargetThread, ID: "t1"}, Surface: "thread.notices"}
	require.Contains(t, rig.store.items, want)
}

func TestDecorationsOfAThreadFromACallWithoutASpace(t *testing.T) {
	migrating, err := event.NewOrigin(event.OriginKindEvent, scope.MigrateOrigin)
	require.NoError(t, err)
	cases := []spacelessCase{
		{name: "migrate uses the thread's space", origin: migrating, thread: "t1", space: "space-9"},
		{name: "migrate names a thread that is gone", origin: migrating, thread: "t2", failed: true},
		{name: "any other call keeps its own", origin: event.UserOrigin(), thread: "t1"},
	}
	for _, tt := range cases {
		t.Run(tt.name, tt.run)
	}
}

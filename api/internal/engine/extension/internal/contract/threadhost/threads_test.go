package threadhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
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
	writes      *keyed.Writes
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
) *keyed.Writes {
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
	thread thread.ID,
) int {
	return r.depths[thread]
}

func (r *threadsRig) Carry(
	_ context.Context,
	thread thread.ID,
	depth int,
) {
	r.carried[thread] = depth
}

func (r *threadsRig) Names(
	_ context.Context,
	_ extension.ID,
	thread thread.ID,
) bool {
	return r.handoffs[thread]
}

func (r *threadsRig) api() *threadhost.Threads {
	r.writes = keyed.New(r.ledger, callKey)
	gate := processgate.NewProcessGate(gitOwner, grantBook(r.grants), &failedCalls{})
	return threadhost.NewThreads(gitOwner, gate, threadport.ThreadsPorts{
		Lister: rigFolders{rig: r}, Reader: r, Creator: r, Poster: r, Mover: r, Deleter: r,
		Call: r, Creations: r, Chain: r, Handoffs: r,
	})
}

func (r *threadsRig) ctx(
	origin origin.Origin,
	thread thread.ID,
) context.Context {
	built := model.Context{SpaceID: spaceID, Origin: origin, ThreadID: thread, IdempotencyKey: callKey}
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
) origin.Origin {
	t.Helper()
	return mustOrigin(t, origin.KindEvent, "migrate")
}

func pageOrigin(
	t *testing.T,
) origin.Origin {
	t.Helper()
	return mustOrigin(t, origin.KindPage, "panel")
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
	ctx := rig.ctx(origin.User(), "")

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
) origin.Origin {
	t.Helper()
	return origin.User()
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
) origin.Origin {
	t.Helper()
	return mustOrigin(t, origin.KindAgent, "claude")
}

func eventOrigin(
	t *testing.T,
) origin.Origin {
	t.Helper()
	return mustOrigin(t, origin.KindEvent, "fs.changed")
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
		return verdict.Denied{Denial: verdict.Refused{Reason: notListed}}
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
	trace trace.ID,
	reason string,
) error {
	f.traces = append(f.traces, trace)
	f.reasons = append(f.reasons, reason)
	return f.err
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) origin.Origin {
	t.Helper()
	origin, err := origin.New(kind, name)
	require.NoError(t, err)
	return origin
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

type plainError string

func (e plainError) Error() string { return string(e) }

func assertErr(
	text string,
) error {
	return plainError(text)
}

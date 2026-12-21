package threadhost_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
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
	contract    *contract.Contract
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
	writes      *contract.KeyedWrites
}

func newThreadsRig() *threadsRig {
	return &threadsRig{
		contract: newContract(),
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
) *contract.KeyedWrites {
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
	r.writes = r.contract.KeyedWrites(callKey)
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

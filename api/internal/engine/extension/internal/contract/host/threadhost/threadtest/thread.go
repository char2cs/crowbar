package threadtest

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func FailedWith[O any](
	t *testing.T,
	result runtime.Result[O, runtime.Error],
) runtime.Error {
	t.Helper()
	require.True(t, result.Failed, "the call should have failed")
	return result.Err
}

func NewThreadsRig() *ThreadsRig {
	return &ThreadsRig{
		Contract: scopetest.NewContract(),
		Folders:  []folder.Folder{foldertest.StoredFolder(RigFolderKey, "/a", folder.Ready(), "")},
		Held:     map[model.FolderKey][]threadview.ThreadInfo{},
		Infos:    map[domain.ThreadID]threadview.ThreadInfo{},
		Created:  map[domain.ThreadID]bool{},
		Handoffs: map[domain.ThreadID]bool{},
		Depths:   map[domain.ThreadID]int{},
		Carried:  map[domain.ThreadID]int{},
		Grants:   map[string]error{"agents:start": nil},
	}
}

const RigFolderKey = "wt:/a"

type RigFolders struct{ Rig *ThreadsRig }

func (r RigFolders) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return r.Rig.Folders, r.Rig.ListFailure
}

const RigMinted domain.ThreadID = "thread-new"

type RigMove struct {
	Thread        domain.ThreadID
	Key           model.FolderKey
	Prepare       string
	PrepareValues json.RawMessage
}

const RigOther domain.ThreadID = "thread-8"

const RigThread domain.ThreadID = "thread-9"

const RigUserDir = "user-dir"

type ThreadsRig struct {
	Contract    *contract.Contract
	Folders     []folder.Folder
	Held        map[model.FolderKey][]threadview.ThreadInfo
	Infos       map[domain.ThreadID]threadview.ThreadInfo
	Created     map[domain.ThreadID]bool
	Handoffs    map[domain.ThreadID]bool
	Depths      map[domain.ThreadID]int
	Carried     map[domain.ThreadID]int
	Made        []threadview.ThreadSpec
	Posts       []string
	Moves       []RigMove
	Deletes     []domain.ThreadID
	Failure     error
	ListFailure error
	Grants      map[string]error
	writes      *keyed.Writes
}

func (r *ThreadsRig) Get(
	_ context.Context,
	id domain.ThreadID,
) (
	threadview.ThreadInfo,
	error,
) {
	info, found := r.Infos[id]
	if !found {
		return threadview.ThreadInfo{}, fault.NotFound{What: "thread " + id.String()}
	}
	return info, nil
}

func (r *ThreadsRig) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	key model.FolderKey,
) (
	[]threadview.ThreadInfo,
	error,
) {
	return r.Held[key], nil
}

func (r *ThreadsRig) Create(
	_ context.Context,
	_ domain.ExtensionID,
	spec threadview.ThreadSpec,
) (
	domain.ThreadID,
	error,
) {
	r.Made = append(r.Made, spec)
	return RigMinted, r.Failure
}

func (r *ThreadsRig) Post(
	_ context.Context,
	_ domain.ThreadID,
	body string,
) error {
	r.Posts = append(r.Posts, body)
	return r.Failure
}

func (r *ThreadsRig) Move(
	_ context.Context,
	_ domain.ExtensionID,
	id domain.ThreadID,
	key model.FolderKey,
	prepare string,
	prepareValues json.RawMessage,
) error {
	r.Moves = append(r.Moves, RigMove{Thread: id, Key: key, Prepare: prepare, PrepareValues: prepareValues})
	return r.Failure
}

func (r *ThreadsRig) Delete(
	_ context.Context,
	id domain.ThreadID,
) error {
	r.Deletes = append(r.Deletes, id)
	return r.Failure
}

func (r *ThreadsRig) Writes(
	_ context.Context,
) *keyed.Writes {
	return r.writes
}

func (r *ThreadsRig) CreatedThread(
	_ context.Context,
	id domain.ThreadID,
) bool {
	return r.Created[id]
}

func (r *ThreadsRig) RecordThread(
	_ context.Context,
	id domain.ThreadID,
) {
	r.Created[id] = true
}

func (r *ThreadsRig) Depth(
	_ context.Context,
	thread domain.ThreadID,
) int {
	return r.Depths[thread]
}

func (r *ThreadsRig) Carry(
	_ context.Context,
	thread domain.ThreadID,
	depth int,
) {
	r.Carried[thread] = depth
}

func (r *ThreadsRig) Names(
	_ context.Context,
	_ domain.ExtensionID,
	thread domain.ThreadID,
) bool {
	return r.Handoffs[thread]
}

func (r *ThreadsRig) Api() *threadhost.Threads {
	r.writes = r.Contract.KeyedWrites(foldertest.CallKey)
	gate := gate.New(foldertest.GitOwner, gatetest.GrantBook(r.Grants), &gatetest.FailedCalls{})
	return threadhost.New(foldertest.GitOwner, gate, threadport.Ports{
		Lister: RigFolders{Rig: r}, Reader: r, Creator: r, Poster: r, Mover: r, Deleter: r,
		Call: r, Creations: r, Chain: r, Handoffs: r,
	})
}

func (r *ThreadsRig) Ctx(
	origin domain.Origin,
	thread domain.ThreadID,
) context.Context {
	built := model.Context{SpaceID: foldertest.SpaceID, Origin: origin, ThreadID: thread, IdempotencyKey: foldertest.CallKey}
	return bound.Bind(context.Background(), built)
}

func (r *ThreadsRig) Hold(
	key model.FolderKey,
	info threadview.ThreadInfo,
) {
	info.SpaceID = foldertest.SpaceID
	r.Infos[info.ID] = info
	r.Held[key] = append(r.Held[key], info)
}

func (r *ThreadsRig) Know(
	id domain.ThreadID,
) {
	r.Infos[id] = threadview.ThreadInfo{ID: id, SpaceID: foldertest.SpaceID}
}

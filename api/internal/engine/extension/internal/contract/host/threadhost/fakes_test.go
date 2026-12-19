package threadhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
)

func AgentOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return MustOrigin(t, domain.OriginKindAgent, "claude")
}

func AssertErr(
	text string,
) error {
	return plainError(text)
}

const CallKey domain.IdempotencyKey = "call-1"

func EventOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return MustOrigin(t, domain.OriginKindEvent, "fs.changed")
}

const GitOwner domain.ExtensionID = "git"

type plainError string

func (e plainError) Error() string { return string(e) }

const SpaceID = "space-1"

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

func UserOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return domain.UserOrigin()
}

func Ptr[T any](value T) *T { return &value }

func FailedWith[O any](
	t *testing.T,
	result runtime.Result[O, runtime.Error],
) runtime.Error {
	t.Helper()
	require.True(t, result.Failed, "the call should have failed")
	return result.Err
}

func NewThreadsRig() *threadsRig {
	return &threadsRig{
		Contract: NewContract(),
		Folders:  []folder.Folder{StoredFolder(RigFolderKey, "/a", folder.Ready(), "")},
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

type rigFolders struct{ Rig *threadsRig }

func (r rigFolders) List(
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

type rigMove struct {
	Thread        domain.ThreadID
	Key           model.FolderKey
	Prepare       string
	PrepareValues json.RawMessage
}

const RigOther domain.ThreadID = "thread-8"

const RigThread domain.ThreadID = "thread-9"

type threadsRig struct {
	Contract    contract.Contract
	Folders     []folder.Folder
	Held        map[model.FolderKey][]threadview.ThreadInfo
	Infos       map[domain.ThreadID]threadview.ThreadInfo
	Created     map[domain.ThreadID]bool
	Handoffs    map[domain.ThreadID]bool
	Depths      map[domain.ThreadID]int
	Carried     map[domain.ThreadID]int
	Made        []threadview.ThreadSpec
	Posts       []string
	Moves       []rigMove
	Deletes     []domain.ThreadID
	Failure     error
	ListFailure error
	Grants      map[string]error
	writes      keyed.Writes
}

func (r *threadsRig) Get(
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

func (r *threadsRig) List(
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

func (r *threadsRig) Create(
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

func (r *threadsRig) Post(
	_ context.Context,
	_ domain.ThreadID,
	body string,
) error {
	r.Posts = append(r.Posts, body)
	return r.Failure
}

func (r *threadsRig) Move(
	_ context.Context,
	_ domain.ExtensionID,
	id domain.ThreadID,
	key model.FolderKey,
	prepare string,
	prepareValues json.RawMessage,
) error {
	r.Moves = append(r.Moves, rigMove{Thread: id, Key: key, Prepare: prepare, PrepareValues: prepareValues})
	return r.Failure
}

func (r *threadsRig) Delete(
	_ context.Context,
	id domain.ThreadID,
) error {
	r.Deletes = append(r.Deletes, id)
	return r.Failure
}

func (r *threadsRig) Writes(
	_ context.Context,
) keyed.Writes {
	return r.writes
}

func (r *threadsRig) CreatedThread(
	_ context.Context,
	id domain.ThreadID,
) bool {
	return r.Created[id]
}

func (r *threadsRig) RecordThread(
	_ context.Context,
	id domain.ThreadID,
) {
	r.Created[id] = true
}

func (r *threadsRig) Depth(
	_ context.Context,
	thread domain.ThreadID,
) int {
	return r.Depths[thread]
}

func (r *threadsRig) Carry(
	_ context.Context,
	thread domain.ThreadID,
	depth int,
) {
	r.Carried[thread] = depth
}

func (r *threadsRig) Names(
	_ context.Context,
	_ domain.ExtensionID,
	thread domain.ThreadID,
) bool {
	return r.Handoffs[thread]
}

func (r *threadsRig) Api() threadhost.Threads {
	r.writes = r.Contract.KeyedWrites(CallKey)
	gate := gate.New(GitOwner, grantBook(r.Grants), NewFailedCalls())
	return threadhost.New(GitOwner, gate, threadport.Ports{
		Lister: rigFolders{Rig: r}, Reader: r, Creator: r, Poster: r, Mover: r, Deleter: r,
		Call: r, Creations: r, Chain: r, Handoffs: r,
	})
}

func (r *threadsRig) Ctx(
	origin domain.Origin,
	thread domain.ThreadID,
) context.Context {
	built := model.Context{SpaceID: SpaceID, Origin: origin, ThreadID: thread, IdempotencyKey: CallKey}
	return bound.Bind(context.Background(), built)
}

func (r *threadsRig) Hold(
	key model.FolderKey,
	info threadview.ThreadInfo,
) {
	info.SpaceID = SpaceID
	r.Infos[info.ID] = info
	r.Held[key] = append(r.Held[key], info)
}

func (r *threadsRig) Know(
	id domain.ThreadID,
) {
	r.Infos[id] = threadview.ThreadInfo{ID: id, SpaceID: SpaceID}
}

func NewFailedCalls() *failedCalls {
	return &failedCalls{}
}

type failedCalls struct {
	Traces  []domain.TraceID
	Reasons []string
	Err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) error {
	f.Traces = append(f.Traces, trace)
	f.Reasons = append(f.Reasons, reason)
	return f.Err
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refused{Reason: NotListed}}
	}
	return result
}

func NeedsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

const NotListed = "not in manifest"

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

func MustOrigin(
	t *testing.T,
	kind string,
	name string,
) domain.Origin {
	t.Helper()
	origin, err := domain.NewOrigin(kind, name)
	require.NoError(t, err)
	return origin
}

func NewContract() contract.Contract {
	return contract.New(NewFixedClock(Epoch()), NewMemoryLedger())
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

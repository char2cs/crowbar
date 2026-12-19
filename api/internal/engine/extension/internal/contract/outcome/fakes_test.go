package outcome_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
)

const CapabilityReadWrite = "fs:read-write"

func (h *harness) Files(
	grants gate.Grants,
	allocated ...string,
) (
	files filesystemhost.Filesystem,
) {
	return filesystemhost.New(h.Gate(grants), h.Roots(allocated...), h.Broker)
}

func NewAllocatedDirs(
	dirs []string,
	err error,
) allocatedDirs {
	return allocatedDirs{Dirs: dirs, Err: err}
}

type allocatedDirs struct {
	Dirs []string
	Err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return a.Dirs, a.Err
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

func NewFailingGrants(
	err error,
) failingGrants {
	return failingGrants{Err: err}
}

type failingGrants struct {
	Err error
}

func (f failingGrants) Check(
	_ context.Context,
	_ domain.ExtensionID,
	_ registry.Capability,
) error {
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

type harness struct {
	Space  string
	Home   string
	Broker *broker.Broker
	Leases *failedCalls
	Built  model.Context
}

func (h *harness) Ctx() (bounded context.Context) {
	return bound.Bind(context.Background(), h.Built)
}

func (h *harness) Gate(
	grants gate.Grants,
) (
	built gate.Gate,
) {
	return gate.New(ImportOwner, grants, h.Leases)
}

func (h *harness) Roots(
	allocated ...string,
) (
	roots boundary.Roots,
) {
	return boundary.New(ImportOwner, NewAllocatedDirs(allocated, nil))
}

const ImportOwner domain.ExtensionID = "ext-a"

const ImportTrace domain.TraceID = "trace-1"

type memoryVault struct {
	Items map[string]string
	Err   error
}

func (m memoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.Err != nil {
		return "", m.Err
	}
	value, ok := m.Items[key]
	if !ok {
		return "", rejection.ErrSecretMissing
	}
	return value, nil
}

func (m memoryVault) Set(
	key string,
	value string,
) error {
	if m.Err != nil {
		return m.Err
	}
	m.Items[key] = value
	return nil
}

func (m memoryVault) Delete(
	key string,
) error {
	delete(m.Items, key)
	return nil
}

func NeedsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

func NewHarness(
	t *testing.T,
	client *http.Client,
	vault memoryVault,
) (
	h *harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = ShortWait
	limits.Grace = ShortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		broker.SystemClock(),
		t.TempDir(),
		home,
		client,
		vault,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	call := SampleCall()
	call.SpaceRoot = space
	call.TraceID = ImportTrace
	built := NewContract().Action(call, domain.UserOrigin())
	return &harness{
		Space:  space,
		Home:   home,
		Broker: host,
		Leases: NewFailedCalls(),
		Built:  built,
	}
}

const NotListed = "not in manifest"

const ShortWait = 50 * time.Millisecond

type memoryStorage struct {
	Entries  map[string]model.Entry
	Blobs    map[string][]byte
	Revision uint64
	Baseline uint64
	Failure  error
}

func (m *memoryStorage) Get(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
) (
	entry model.Entry,
	found bool,
	err error,
) {
	entry, found = m.Entries[key]
	return entry, found, m.Failure
}

func (m *memoryStorage) List(
	_ context.Context,
	_ domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.Entries {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.Failure
}

func (m *memoryStorage) Set(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	current := m.Entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return 0, fault.Conflict{Revision: current.Revision}
	}
	m.Revision++
	m.Entries[key] = model.Entry{Value: value, Revision: m.Revision}
	return m.Revision, m.Failure
}

func (m *memoryStorage) Delete(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	ifRevision *uint64,
) error {
	current := m.Entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return fault.Conflict{Revision: current.Revision}
	}
	delete(m.Entries, key)
	return m.Failure
}

func (m *memoryStorage) Batch(
	ctx context.Context,
	owner domain.ExtensionID,
	ops []storageop.StorageOp,
) error {
	for _, op := range ops {
		if err := m.Apply(ctx, owner, op); err != nil {
			return err
		}
	}
	return nil
}

func (m *memoryStorage) Apply(
	ctx context.Context,
	owner domain.ExtensionID,
	op storageop.StorageOp,
) (
	err error,
) {
	if op.Kind == storageop.StorageSet {
		_, err = m.Set(ctx, owner, op.Key, op.Value, op.IfRevision)
		return err
	}
	return m.Delete(ctx, owner, op.Key, op.IfRevision)
}

func (m *memoryStorage) GetBlob(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	data, found = m.Blobs[key]
	return data, found, m.Failure
}

func (m *memoryStorage) ListBlobs(
	_ context.Context,
	_ domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.Blobs {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.Failure
}

func (m *memoryStorage) PutBlob(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	data []byte,
) error {
	m.Blobs[key] = data
	return m.Failure
}

func (m *memoryStorage) DeleteBlob(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
) error {
	delete(m.Blobs, key)
	return m.Failure
}

func (m *memoryStorage) Used(
	_ context.Context,
	_ domain.ExtensionID,
) (
	bytes uint64,
	err error,
) {
	bytes = m.Baseline
	for _, entry := range m.Entries {
		bytes += uint64(len(entry.Value))
	}
	for _, data := range m.Blobs {
		bytes += uint64(len(data))
	}
	return bytes, nil
}

func (m *memoryStorage) Ports() storagehost.Ports {
	return storagehost.Ports{Entries: m, Writes: m, Batches: m, Blobs: m, Puts: m, Usage: m}
}

func NewMemoryStorage() *memoryStorage {
	return &memoryStorage{Entries: map[string]model.Entry{}, Blobs: map[string][]byte{}}
}

func NewStorage(
	memory *memoryStorage,
) storagehost.Storage {
	return storagehost.New(Owner, memory.Ports())
}

const Owner domain.ExtensionID = "git"

type allocateCall struct {
	Hint    string
	RetryOf model.FolderKey
}

const Allocated = "/home/u/.crowbar/spaces/space-1/git/feat.1"

func AssertErr(
	text string,
) error {
	return plainError(text)
}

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

type plainError string

func (e plainError) Error() string { return string(e) }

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

func WiredError(
	t *testing.T,
	err runtime.Error,
) runtime.Error {
	t.Helper()
	require.NotNil(t, err, "the call should have failed")
	return err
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

func Refused(
	reason string,
) runtime.Error {
	return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: reason}}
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

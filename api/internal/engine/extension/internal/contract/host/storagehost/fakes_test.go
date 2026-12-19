package storagehost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func NewCalls(
	extension domain.ExtensionID,
	table *continuation.Table,
) callhost.Calls {
	return callhost.New(extension, table, table)
}

func NewTable() *continuation.Table {
	return continuation.New(&steppingContinuationClock{now: Epoch()})
}

type steppingContinuationClock struct{ now time.Time }

func (c *steppingContinuationClock) Now() time.Time { return c.now }

func (c *steppingContinuationClock) After(
	time.Duration,
) <-chan time.Time {
	return make(chan time.Time)
}

type constraintRig struct {
	Store   *memoryConstraints
	Folders *memoryFolders
	Cover   *fakeCover
	Imports constrainthost.Constraints
}

func NewCover(
	paths map[string]bool,
) *fakeCover {
	return &fakeCover{Paths: paths}
}

type fakeCover struct {
	Paths   map[string]bool
	Failure error
	Asked   []string
}

func (f *fakeCover) Covers(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	path string,
) (
	covered bool,
	err error,
) {
	f.Asked = append(f.Asked, path)
	return f.Paths[path], f.Failure
}

type memoryConstraints struct {
	Rules map[string][]ruleset.Rule
}

func (m *memoryConstraints) Set(
	_ context.Context,
	extension string,
	folder string,
	rules []ruleset.Rule,
) error {
	m.Rules[extension+"/"+folder] = rules
	return nil
}

func (m *memoryConstraints) Clear(
	_ context.Context,
	extension string,
	folder string,
) error {
	delete(m.Rules, extension+"/"+folder)
	return nil
}

func NewFolders(
	owned []folder.Folder,
) *memoryFolders {
	return &memoryFolders{Owned: owned}
}

type memoryFolders struct {
	Owned   []folder.Folder
	Failure error
	Asked   []string
}

func (m *memoryFolders) List(
	_ context.Context,
	extension domain.ExtensionID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	m.Asked = append(m.Asked, extension.String()+"@"+spaceID)
	return m.Owned, m.Failure
}

func NewConstraintRig() (
	rig *constraintRig,
) {
	rig = &constraintRig{
		Store: &memoryConstraints{Rules: map[string][]ruleset.Rule{}},
		Folders: NewFolders([]folder.Folder{
			{ID: "wt-1", Path: "/home/u/.crowbar/spaces/s/git/feat"},
			{ID: "repo-1"},
		}),
		Cover: NewCover(map[string]bool{"/home/u/.crowbar/spaces/s/git/feat": true}),
	}
	rig.Imports = constrainthost.New(Owner, constrainthost.Ports{Store: rig.Store, Folders: rig.Folders, Cover: rig.Cover})
	return rig
}

type decorationRig struct {
	Store   *memoryDecorations
	Paths   map[string]bool
	Imports decorationhost.Decorations
}

type memoryDecorations struct {
	Items   map[subject.Key][]facet.Item
	Failure error
}

func (m *memoryDecorations) Get(
	_ context.Context,
	key subject.Key,
) (
	[]facet.Item,
	error,
) {
	return m.Items[key], m.Failure
}

func (m *memoryDecorations) Set(
	_ context.Context,
	key subject.Key,
	items []facet.Item,
) error {
	m.Items[key] = items
	return m.Failure
}

func (m *memoryDecorations) Clear(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.Items, key)
	return m.Failure
}

func NewDecorationRig() (
	rig *decorationRig,
) {
	paths := map[string]bool{"/src/crowbar": true}
	rig = &decorationRig{
		Store: &memoryDecorations{Items: map[subject.Key][]facet.Item{}},
		Paths: paths,
	}
	rig.Imports = decorationhost.New(Owner, decorationhost.Ports{
		Store: rig.Store,
		Folders: NewFolders([]folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}),
		Cover:  NewCover(paths),
		Panels: ownedPanels{"changes": true},
	})
	return rig
}

type ownedPanels map[string]bool

func (p ownedPanels) Owns(
	_ domain.ExtensionID,
	panel string,
) bool {
	return p[panel]
}

type fakeSchemas map[string]string

func (f fakeSchemas) Schema(
	_ domain.ExtensionID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	raw, declared := f[name]
	return json.RawMessage(raw), declared
}

func NewHostAtomic() hostAtomic {
	return hostAtomic{}
}

type hostAtomic struct{}

func (hostAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	return fn("host-tx")
}

func NewEvents(
	emitted *recordedFacts,
	clock scope.Clock,
) eventhost.Events {
	return eventhost.New(Owner, fakeSchemas{"git.review-changed": ReviewSchema}, emitted, NewHostAtomic(), clock)
}

type recordedFacts struct {
	Facts   []event.Fact
	Txs     []any
	Failure error
}

func (r *recordedFacts) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	r.Facts = append(r.Facts, fact)
	r.Txs = append(r.Txs, tx)
	return r.Failure
}

const ReviewSchema = `{"type":"object","required":["thread"],"properties":{"thread":{"type":"string"}},"additionalProperties":false}`

type steppingClock struct{ Current time.Time }

func (c *steppingClock) Now() time.Time { return c.Current }

func Ptr[T any](value T) *T { return &value }

func NewLog(
	out *bytes.Buffer,
	clock scope.Clock,
	status loghost.Status,
) loghost.Log {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return loghost.New(Owner, logger, clock, status)
}

type recordedStatus struct {
	Lines   map[domain.ExtensionID][]loghost.StatusLine
	Failure error
}

func (r *recordedStatus) Replace(
	_ context.Context,
	extension domain.ExtensionID,
	lines []loghost.StatusLine,
) error {
	r.Lines[extension] = lines
	return r.Failure
}

type memoryRecords struct {
	Records map[string]migrationhost.Record
	Failure error
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*migrationhost.Record,
	error,
) {
	record, found := m.Records[id]
	if !found {
		return nil, m.Failure
	}
	return &record, m.Failure
}

func (m *memoryRecords) Save(
	_ context.Context,
	item migrationhost.Record,
) error {
	m.Records[item.Extension] = item
	return m.Failure
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.Records, id)
	return m.Failure
}

func NewMemoryRecords() *memoryRecords {
	return &memoryRecords{Records: map[string]migrationhost.Record{}}
}

func NewSettings(
	values map[setting.Key]string,
	failure error,
) *fakeSettings {
	return &fakeSettings{Values: values, Failure: failure}
}

type fakeSettings struct {
	Values  map[setting.Key]string
	Asked   []string
	Failure error
}

func (f *fakeSettings) Get(
	_ context.Context,
	key setting.Key,
	spaceID string,
) (
	value setting.Value,
	found bool,
	err error,
) {
	f.Asked = append(f.Asked, string(key)+"@"+spaceID)
	raw, found := f.Values[key]
	return setting.Value{Key: key, Space: spaceID, Raw: raw}, found, f.Failure
}

func DeleteOp(
	key string,
) runtime.StorageOp {
	return runtime.StorageOpDelete{Value: runtime.Tuple2[string, *uint64]{F0: key}}
}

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

func SetOp(
	key string,
	value string,
) runtime.StorageOp {
	return runtime.StorageOpSet{Value: runtime.Tuple3[string, []uint8, *uint64]{F0: key, F1: []byte(value)}}
}

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

package extension_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type batchWriter struct{}

func (batchWriter) Batch(
	_ context.Context,
	_ domain.ExtensionID,
	_ []extension.StorageOp,
) error {
	return nil
}

type blobReader struct{}

func (blobReader) GetBlob(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	data []byte,
	found bool,
	err error,
) {
	return nil, false, nil
}

func (blobReader) ListBlobs(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type blobWriter struct{}

func (blobWriter) PutBlob(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ []byte,
) error {
	return nil
}

func (blobWriter) DeleteBlob(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) error {
	return nil
}

type emitter struct{}

func (emitter) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	return nil
}

type txEmitter struct {
	mu  sync.Mutex
	txs []any
}

func (e *txEmitter) Emit(
	_ context.Context,
	tx any,
	_ event.Fact,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.txs = append(e.txs, tx)
	return nil
}

func (e *txEmitter) transactions() []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]any(nil), e.txs...)
}

type signaler struct{}

func (signaler) Signal(
	_ event.Signal,
) {
}

type entryReader struct{}

func (entryReader) Get(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	entry extension.Entry,
	found bool,
	err error,
) {
	return extension.Entry{}, false, nil
}

func (entryReader) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type entryWriter struct{}

func (entryWriter) Set(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ []byte,
	_ *uint64,
) (
	uint64,
	error,
) {
	return 0, nil
}

func (entryWriter) Delete(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ *uint64,
) error {
	return nil
}

type folderLister struct{}

func (folderLister) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return nil, nil
}

type folderWriter struct{}

func (folderWriter) Upsert(
	_ context.Context,
	_ domain.ExtensionID,
	_ extension.FolderSpec,
	_ uint64,
) (
	folder.Folder,
	error,
) {
	return folder.Folder{}, nil
}

func (folderWriter) Remove(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ extension.FolderKey,
) error {
	return nil
}

type iconStore struct{}

func (iconStore) PutIcon(
	_ context.Context,
	_ []byte,
) (
	string,
	error,
) {
	return "", nil
}

type ignoreSetter struct{}

func (ignoreSetter) SetIgnorePatterns(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ extension.FolderKey,
	_ []string,
) error {
	return nil
}

type operationCancel struct{}

func (operationCancel) Cancelled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return false, nil
}

type operationFinisher struct {
	mu     sync.Mutex
	failed map[string]string
}

func (*operationFinisher) Succeed(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}

func (f *operationFinisher) Fail(
	_ context.Context,
	id string,
	reason string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed[id] = reason
	return nil
}

func (f *operationFinisher) reasonOf(
	id string,
) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failed[id]
}

type operationLease struct{}

func (operationLease) Renew(
	_ context.Context,
	_ string,
) error {
	return nil
}

func (operationLease) SaveState(
	_ context.Context,
	_ string,
	_ json.RawMessage,
) error {
	return nil
}

type operationStarter struct{}

func (operationStarter) Start(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ operation.Kind,
	_ string,
	_ extension.FolderKey,
	_ domain.ThreadID,
	_ domain.Origin,
) (
	string,
	error,
) {
	return "op-1", nil
}

type pathAllocator struct{}

func (pathAllocator) AllocatePath(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ string,
	_ extension.FolderKey,
) (
	string,
	error,
) {
	return "", nil
}

type settingReader struct{}

func (settingReader) Get(
	_ context.Context,
	_ setting.Key,
	_ string,
) (
	value setting.Value,
	found bool,
	err error,
) {
	return setting.Value{}, false, nil
}

type spaceReader struct{}

func (spaceReader) Get(
	_ context.Context,
	_ string,
) (
	space.Space,
	error,
) {
	return space.Space{}, nil
}

func (spaceReader) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return nil, nil
}

type store struct{}

func (store) FindByKey(
	_ context.Context,
	_ string,
) (
	*extension.Entry,
	error,
) {
	return nil, nil
}

func (store) Save(
	_ context.Context,
	_ extension.Entry,
) error {
	return nil
}

func (store) Delete(
	_ context.Context,
	_ string,
) error {
	return nil
}

type storeTx struct{ store }

func (storeTx) FindAll(
	_ context.Context,
) (
	[]extension.Entry,
	error,
) {
	return nil, nil
}

func (storeTx) Native() any {
	return nil
}

type storeAtomic struct{}

func (storeAtomic) Atomically(
	_ context.Context,
	_ func(tx port.StoreTx[extension.Entry, string]) error,
) error {
	return nil
}

type threadCreator struct{}

func (threadCreator) Create(
	_ context.Context,
	_ domain.ExtensionID,
	_ extension.ThreadSpec,
) (
	domain.ThreadID,
	error,
) {
	return "", nil
}

type threadDeleter struct{}

func (threadDeleter) Delete(
	_ context.Context,
	_ domain.ThreadID,
) error {
	return nil
}

type threadMover struct{}

func (threadMover) Move(
	_ context.Context,
	_ domain.ExtensionID,
	_ domain.ThreadID,
	_ extension.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	return nil
}

type threadPoster struct{}

func (threadPoster) Post(
	_ context.Context,
	_ domain.ThreadID,
	_ string,
) error {
	return nil
}

type threadReader struct{}

func (threadReader) Get(
	_ context.Context,
	_ domain.ThreadID,
) (
	extension.ThreadInfo,
	error,
) {
	return extension.ThreadInfo{}, nil
}

func (threadReader) List(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ extension.FolderKey,
) (
	[]extension.ThreadInfo,
	error,
) {
	return nil, nil
}

var (
	_ port.BatchWriter                          = batchWriter{}
	_ port.BlobReader                           = blobReader{}
	_ port.BlobWriter                           = blobWriter{}
	_ port.Emitter                              = emitter{}
	_ port.Signaler                             = signaler{}
	_ port.EntryReader                          = entryReader{}
	_ port.EntryWriter                          = entryWriter{}
	_ port.FolderLister                         = folderLister{}
	_ port.FolderWriter                         = folderWriter{}
	_ port.IconStore                            = iconStore{}
	_ port.IgnoreSetter                         = ignoreSetter{}
	_ port.OperationCancel                      = operationCancel{}
	_ port.OperationFinisher                    = (*operationFinisher)(nil)
	_ port.OperationLease                       = operationLease{}
	_ port.OperationStarter                     = operationStarter{}
	_ port.PathAllocator                        = pathAllocator{}
	_ port.SettingReader                        = settingReader{}
	_ port.SpaceReader                          = spaceReader{}
	_ port.Store[extension.Entry, string]       = store{}
	_ port.StoreTx[extension.Entry, string]     = storeTx{}
	_ port.StoreAtomic[extension.Entry, string] = storeAtomic{}
	_ port.ThreadCreator                        = threadCreator{}
	_ port.ThreadDeleter                        = threadDeleter{}
	_ port.ThreadMover                          = threadMover{}
	_ port.ThreadPoster                         = threadPoster{}
	_ port.ThreadReader                         = threadReader{}
)

func TestRootAliasesAreIdenticalToModelTypes(t *testing.T) {
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"entry", extension.Entry{}, model.Entry{}},
		{"storage op", extension.StorageOp{}, model.StorageOp{}},
		{"conflict", extension.Conflict{}, model.Conflict{}},
		{"storage set", extension.StorageSet, model.StorageSet},
		{"storage delete", extension.StorageDelete, model.StorageDelete},
		{"folder spec", extension.FolderSpec{}, model.FolderSpec{}},
		{"thread spec", extension.ThreadSpec{}, model.ThreadSpec{}},
		{"thread info", extension.ThreadInfo{}, model.ThreadInfo{}},
		{"folder key", extension.FolderKey(""), model.FolderKey("")},
		{"storage op kind", extension.StorageOpKind(""), model.StorageOpKind("")},
		{"thread state", extension.ThreadState(""), model.ThreadState("")},
		{"turn info", extension.TurnInfo{}, model.TurnInfo{}},
		{"turn status", extension.TurnStatus(""), model.TurnStatus("")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.IsType(t, tt.want, tt.got)
		})
	}
}

func TestExitOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    int
	}{
		{name: "still on", message: extension.ErrStillOn.Error() + ": demo", want: 15},
		{name: "bundled", message: extension.ErrBundled.Error() + ": git", want: 16},
		{name: "unknown", message: "boom", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, extension.ExitOf(tc.message))
		})
	}
	require.Equal(t, "git", extension.BundledID.String())
}

var _ migration.HandoffStore = (*extension.Handoff)(nil)

func TestHandoff_PutKeepsEntriesPerOwner(t *testing.T) {
	tests := []struct {
		name string
		puts map[string][]byte
	}{
		{"one key", map[string][]byte{"locks/": []byte("a")}},
		{"several keys", map[string][]byte{"locks/": []byte("a"), "review/": []byte("b"), "move/t-1": []byte("c")}},
		{"move key", map[string][]byte{"move/t-1": []byte("second")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := newMemory(recordOwner)
			handoff := extension.NewHandoff(extension.Stores{Migration: records}, domain.ExtensionID("git"))
			putAll(t, handoff, tc.puts)

			record, err := records.FindByKey(context.Background(), "git")
			require.NoError(t, err)
			require.NotNil(t, record)
			var kept map[string][]byte
			require.NoError(t, json.Unmarshal(record.Entries, &kept))
			require.Equal(t, tc.puts, kept)
		})
	}
}

func TestHandoff_PutLatestValueWins(t *testing.T) {
	records := newMemory(recordOwner)
	handoff := extension.NewHandoff(extension.Stores{Migration: records}, domain.ExtensionID("git"))
	require.NoError(t, handoff.Put(context.Background(), "k", []byte("one")))
	require.NoError(t, handoff.Put(context.Background(), "k", []byte("two")))

	record, err := records.FindByKey(context.Background(), "git")
	require.NoError(t, err)
	var kept map[string][]byte
	require.NoError(t, json.Unmarshal(record.Entries, &kept))
	require.Equal(t, map[string][]byte{"k": []byte("two")}, kept)
}

func putAll(
	t *testing.T,
	handoff *extension.Handoff,
	puts map[string][]byte,
) {
	t.Helper()
	for key, value := range puts {
		require.NoError(t, handoff.Put(context.Background(), key, value))
	}
}

func recordOwner(item extension.MigrationRecord) string {
	return item.Extension
}

func TestMigrateDecorations(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	require.NoError(t, extension.MigrateDecorations(db))
	require.NoError(t, extension.MigrateDecorations(db))

	require.True(t, db.Migrator().HasTable(&extension.RevisionRecord{}))
	require.True(t, db.Migrator().HasTable("extension_decorations"))
}

var (
	_ extensionlife.QueueFiles   = (*extension.Incoming)(nil)
	_ extensionlife.QueueSettler = (*extension.Incoming)(nil)
	_ extensionlife.QueueChanges = (*extension.Incoming)(nil)
)

const (
	queuedPackageName = "demo-1.0.0.crowbar-ext"
	queuedRequestName = "uninstall-demo.json"
	changeDeadline    = 10 * time.Second
)

func (r *rig) queue(
	t *testing.T,
	name string,
	content []byte,
) (
	path string,
) {
	t.Helper()
	dir := filepath.Join(r.home, "incoming")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	path = filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func TestIncomingPendingDescribesEachQueuedFile(t *testing.T) {
	r := newRig(t)
	raw, err := os.ReadFile(packageOf(t))
	require.NoError(t, err)
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	r.queue(t, queuedPackageName, raw)
	r.queue(t, queuedRequestName, []byte(`{"id":"demo","version":"1.0.0","digest":"abc"}`))
	r.queue(t, "broken.crowbar-ext", []byte("nope"))
	r.queue(t, "uninstall-bad.json", []byte("nope"))
	r.queue(t, "uninstall-id.json", []byte(`{"id":"Bad_Id"}`))

	entries, err := extension.NewIncoming(r.ext).Pending(t.Context())

	require.NoError(t, err)
	byName := map[string]local.Entry{}
	for _, entry := range entries {
		byName[filepath.Base(entry.Path)] = entry
	}
	require.Len(t, byName, 5)
	pkg := byName[queuedPackageName]
	assert.Equal(t, local.QueuedPackage, pkg.Kind)
	assert.Equal(t, demoID, pkg.ID)
	assert.Equal(t, "1.0.0", pkg.Release.Version.String())
	assert.Equal(t, digest, pkg.Release.Digest)
	require.NoError(t, pkg.Invalid)
	request := byName[queuedRequestName]
	assert.Equal(t, local.QueuedUninstall, request.Kind)
	assert.Equal(t, demoID, request.ID)
	assert.Equal(t, "abc", request.Release.Digest)
	require.NoError(t, request.Invalid)
	require.Error(t, byName["broken.crowbar-ext"].Invalid)
	require.Error(t, byName["uninstall-bad.json"].Invalid)
	require.Error(t, byName["uninstall-id.json"].Invalid)
}

func TestIncomingPendingOfAnEmptyQueue(t *testing.T) {
	entries, err := extension.NewIncoming(newRig(t).ext).Pending(t.Context())

	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestIncomingSettlesQueuedFiles(t *testing.T) {
	r := newRig(t)
	incoming := extension.NewIncoming(r.ext)
	discarded := r.queue(t, "a.crowbar-ext", []byte("x"))
	quarantined := r.queue(t, "b.crowbar-ext", []byte("x"))

	require.NoError(t, incoming.Discard(discarded))
	require.NoError(t, incoming.Quarantine(quarantined))

	assert.NoFileExists(t, discarded)
	assert.NoFileExists(t, quarantined)
	assert.FileExists(t, filepath.Join(r.home, "incoming", "failed", "b.crowbar-ext"))
}

func TestIncomingChangesSignalsAQueuedFile(t *testing.T) {
	r := newRig(t)
	ctx := t.Context()
	changes := extension.NewIncoming(r.ext).Changes(ctx)

	r.queue(t, queuedPackageName, []byte("x"))

	select {
	case _, open := <-changes:
		assert.True(t, open)
	case <-time.After(changeDeadline):
		t.Fatal("no change signalled")
	}
}

const oversizedPackage = 33 << 20

type fileKind int

const (
	goodPackage fileKind = iota
	notAPackage
	overTheLimit
	missingFile
)

func newLocal(
	home string,
) *local.Local {
	return local.New(home, filepath.Join(home, "extension.db"), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func queuedNames(
	t *testing.T,
	home string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (k fileKind) path(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	switch k {
	case goodPackage:
		return packageOf(t)
	case notAPackage:
		return writeFile(t, filepath.Join(dir, "broken.crowbar-ext"), []byte("nope"))
	case overTheLimit:
		path := writeFile(t, filepath.Join(dir, "big.crowbar-ext"), nil)
		require.NoError(t, os.Truncate(path, oversizedPackage))
		return path
	case missingFile:
		return filepath.Join(dir, "gone.crowbar-ext")
	}
	return ""
}

func writeFile(
	t *testing.T,
	path string,
	content []byte,
) string {
	t.Helper()
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

type queueCase struct {
	name       string
	kind       fileKind
	want       local.Queued
	wantQueued []string
	wantExit   int
}

func TestLocalQueue(t *testing.T) {
	tests := []queueCase{
		{name: "a good package is queued under its own name", kind: goodPackage, want: local.Queued{ID: demoID, Version: "1.0.0"}, wantQueued: []string{queuedPackageName}},
		{name: "a file that is not a package is refused", kind: notAPackage, wantExit: 10},
		{name: "a package over the limit is refused before any copy", kind: overTheLimit, wantExit: 10},
		{name: "a missing file fails", kind: missingFile, wantExit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c queueCase) check(t *testing.T) {
	home := t.TempDir()

	got, err := newLocal(home).Queue(t.Context(), c.kind.path(t))

	require.Equal(t, c.want, got)
	require.Equal(t, c.wantQueued, queuedNames(t, home))
	if c.wantExit == 0 {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	require.Equal(t, c.wantExit, extension.ExitOf(err.Error()))
}

func TestLocalRequestUninstall(t *testing.T) {
	home := t.TempDir()

	err := newLocal(home).RequestUninstall(extension.UninstallRequest{ID: "demo", Version: "1.0.0", Digest: "abc"})

	require.NoError(t, err)
	require.Equal(t, []string{queuedRequestName}, queuedNames(t, home))
}

type authorCase struct {
	name      string
	installed bool
	want      string
}

func TestLocalAuthor(t *testing.T) {
	tests := []authorCase{
		{name: "the installed manifest names its author", installed: true, want: "Tester"},
		{name: "nothing installed has no author"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	r := newRig(t)
	if c.installed {
		_, err := r.ext.Install(t.Context(), packageOf(t))
		require.NoError(t, err)
	}

	got, err := newLocal(r.home).Author(demoID)

	require.NoError(t, err)
	require.Equal(t, c.want, got)
}

func seedDatabase(
	t *testing.T,
	path string,
	table string,
	records ...registry.Record,
) {
	t.Helper()
	db, err := sql.Open(glebarez.DriverName, path)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE "+table+" (key TEXT PRIMARY KEY, body BLOB)")
	require.NoError(t, err)
	for _, held := range records {
		body, err := json.Marshal(held)
		require.NoError(t, err)
		_, err = db.ExecContext(t.Context(), "INSERT INTO "+table+" (key, body) VALUES (?, ?)", held.ID.String(), body)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
}

type recordsCase struct {
	name    string
	table   string
	garbage bool
	seeded  []registry.Record
	want    []registry.Record
	fails   bool
}

func TestLocalRecords(t *testing.T) {
	enabled := registry.Record{ID: "quill", Desired: "enabled", State: "idle", Current: registry.Release{Version: "1.2.0", Digest: "d1"}}
	disabled := registry.Record{ID: "demo", Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0", Digest: "d2"}}
	tests := []recordsCase{
		{name: "no database yet"},
		{name: "a database without the records table", table: "other"},
		{name: "every record the engine keeps", table: "registry_records", seeded: []registry.Record{enabled, disabled}, want: []registry.Record{disabled, enabled}},
		{name: "a file that is not a database", garbage: true, fails: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c recordsCase) check(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	if c.table != "" {
		seedDatabase(t, path, c.table, c.seeded...)
	}
	if c.garbage {
		require.NoError(t, os.WriteFile(path, []byte("not sqlite at all, not even close"), 0o600))
	}

	got, err := newLocal(home).Records(t.Context())

	require.Equal(t, c.fails, err != nil)
	require.Equal(t, c.want, got)
}

func TestLocalRecordsLeavesTheDatabaseUntouched(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	seedDatabase(t, path, "registry_records", registry.Record{ID: "demo"})
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	_, err = newLocal(home).Records(t.Context())

	require.NoError(t, err)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.Equal(t, []string{"extension.db"}, dirNames(t, home))
}

func dirNames(
	t *testing.T,
	dir string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

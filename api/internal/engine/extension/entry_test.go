package extension_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	extensionoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	extensionspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
	extensionstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type batchWriter struct{}

func (batchWriter) Batch(
	_ context.Context,
	_ domainextension.ID,
	_ []extension.StorageOp,
) error {
	return nil
}

type blobReader struct{}

func (blobReader) GetBlob(
	_ context.Context,
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
	_ string,
	_ []byte,
) error {
	return nil
}

func (blobWriter) DeleteBlob(
	_ context.Context,
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
	_ string,
	_ *uint64,
) error {
	return nil
}

type folderLister struct{}

func (folderLister) List(
	_ context.Context,
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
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
	_ domainextension.ID,
	_ string,
	_ operation.Kind,
	_ string,
	_ extension.FolderKey,
	_ domainthread.ID,
	_ origin.Origin,
) (
	string,
	error,
) {
	return "op-1", nil
}

type pathAllocator struct{}

func (pathAllocator) AllocatePath(
	_ context.Context,
	_ domainextension.ID,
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
	_ func(tx extensionstore.Tx[extension.Entry, string]) error,
) error {
	return nil
}

type threadCreator struct{}

func (threadCreator) Create(
	_ context.Context,
	_ domainextension.ID,
	_ extension.ThreadSpec,
) (
	domainthread.ID,
	error,
) {
	return "", nil
}

type threadDeleter struct{}

func (threadDeleter) Delete(
	_ context.Context,
	_ domainthread.ID,
) error {
	return nil
}

type threadMover struct{}

func (threadMover) Move(
	_ context.Context,
	_ domainextension.ID,
	_ domainthread.ID,
	_ extension.FolderKey,
	_ string,
	_ json.RawMessage,
) error {
	return nil
}

type threadPoster struct{}

func (threadPoster) Post(
	_ context.Context,
	_ domainthread.ID,
	_ string,
) error {
	return nil
}

type threadReader struct{}

func (threadReader) Get(
	_ context.Context,
	_ domainthread.ID,
) (
	extension.ThreadInfo,
	error,
) {
	return extension.ThreadInfo{}, nil
}

func (threadReader) List(
	_ context.Context,
	_ domainextension.ID,
	_ string,
	_ extension.FolderKey,
) (
	[]extension.ThreadInfo,
	error,
) {
	return nil, nil
}

var (
	_ storage.BatchWriter                            = batchWriter{}
	_ storage.BlobReader                             = blobReader{}
	_ storage.BlobWriter                             = blobWriter{}
	_ signal.Emitter                                 = emitter{}
	_ signal.Sender                                  = signaler{}
	_ storage.EntryReader                            = entryReader{}
	_ storage.EntryWriter                            = entryWriter{}
	_ extensionfolder.Lister                         = folderLister{}
	_ extensionfolder.Writer                         = folderWriter{}
	_ extensionfolder.IconStore                      = iconStore{}
	_ extensionfolder.IgnoreSetter                   = ignoreSetter{}
	_ extensionoperation.Canceller                   = operationCancel{}
	_ extensionoperation.Finisher                    = (*operationFinisher)(nil)
	_ extensionoperation.Lease                       = operationLease{}
	_ extensionoperation.Starter                     = operationStarter{}
	_ extensionfolder.PathAllocator                  = pathAllocator{}
	_ extensionspace.SettingReader                   = settingReader{}
	_ extensionspace.Reader                          = spaceReader{}
	_ extensionstore.Keyed[extension.Entry, string]  = store{}
	_ extensionstore.Tx[extension.Entry, string]     = storeTx{}
	_ extensionstore.Atomic[extension.Entry, string] = storeAtomic{}
	_ thread.Creator                                 = threadCreator{}
	_ thread.Deleter                                 = threadDeleter{}
	_ thread.Mover                                   = threadMover{}
	_ thread.Poster                                  = threadPoster{}
	_ thread.Reader                                  = threadReader{}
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

package extension

import (
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Ports struct {
	Registry   *registry.Registry
	Wasm       Wasm
	Broker     *broker.Broker
	Logger     *slog.Logger
	Home       string
	Bundled    []byte
	State      *os.Root
	Folders    FolderPorts
	Threads    ThreadPorts
	Operations OperationPorts
	Storage    StoragePorts
	Stores     Stores
	Spaces     port.SpaceReader
	Settings   port.SettingReader
	Emitter    port.Emitter
	Signals    port.Signaler
}

type FolderPorts struct {
	Lister      port.FolderLister
	Writer      port.FolderWriter
	Ignore      port.IgnoreSetter
	Icons       port.IconStore
	Allocator   port.PathAllocator
	Allocations contract.FoldersAllocations
	Allocated   contract.ProcessAllocations
}

type ThreadPorts struct {
	Reader  port.ThreadReader
	Creator port.ThreadCreator
	Poster  port.ThreadPoster
	Mover   port.ThreadMover
	Deleter port.ThreadDeleter
}

type OperationPorts struct {
	Starter  port.OperationStarter
	Lease    port.OperationLease
	Cancel   port.OperationCancel
	Finisher port.OperationFinisher
}

type Stores struct {
	Idempotency port.Store[IdempotencyRecord, string]
	Migration   port.Store[MigrationRecord, string]
	Constraints port.Store[ConstraintRecord, string]
	Revisions   port.StoreAtomic[RevisionRecord, string]
}

type Wasm interface {
	runtime.Runtime
	CacheEntries() (
		count int,
		err error,
	)
}

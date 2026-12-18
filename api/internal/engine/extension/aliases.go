package extension

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"gorm.io/gorm"
)

type CallContext = contract.ContextCall

type Choice = runtime.Choice

type Conflict = model.Conflict

type ConstraintRecord = constraint.Record

type ConstraintRule = constraint.Rule

type DecorationSnapshot = decoration.Snapshot

type Entry = model.Entry

type Field = runtime.Field

type FieldKind = runtime.FieldKind

type FieldKindMultiselect = runtime.FieldKindMultiselect

type FieldKindSelect = runtime.FieldKindSelect

type FieldKindText = runtime.FieldKindText

type FieldKindToggle = runtime.FieldKindToggle

type FolderKey = model.FolderKey

type FolderSpec = model.FolderSpec

type IdempotencyRecord = idempotency.Record

type MigrationRecord = contract.MigrationRecord

type OptionsSource = runtime.OptionsSource

type OptionsSourceFixed = runtime.OptionsSourceFixed

type OptionsSourceFromAction = runtime.OptionsSourceFromAction

type RevisionRecord = decoration.RevisionRecord

type StorageOp = model.StorageOp

type StorageOpKind = model.StorageOpKind

const (
	StorageSet    = model.StorageSet
	StorageDelete = model.StorageDelete
)

type StoragePorts = contract.StoragePorts

type ThreadInfo = model.ThreadInfo

type ThreadSpec = model.ThreadSpec

type ThreadState = model.ThreadState

type TurnInfo = model.TurnInfo

type TurnStatus = model.TurnStatus

type UninstallRequest = incoming.UninstallRequest

const BundledID = registry.ReservedID

var (
	ErrStillOn = registry.ErrStillOn
	ErrBundled = registry.ErrBundled
)

func ExitOf(
	message string,
) int {
	return registry.ExitOf(message)
}

type Local = local.Local

type QueueEntry = local.Entry

type QueueKind = local.Kind

type Queued = local.Queued

const (
	QueuedPackage   = local.QueuedPackage
	QueuedUninstall = local.QueuedUninstall
)

func NewLocal(
	home string,
	database string,
	logger *slog.Logger,
) *Local {
	return local.New(home, database, logger)
}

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

type Handoff struct {
	store *contract.MigrationStore
	owner domain.ExtensionID
}

func NewHandoff(
	stores Stores,
	owner domain.ExtensionID,
) *Handoff {
	return &Handoff{store: contract.NewMigrationStore(stores.Migration), owner: owner}
}

func (h *Handoff) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return h.store.Put(ctx, h.owner, key, value)
}

func MigrateDecorations(
	db *gorm.DB,
) error {
	return decoration.Migrate(db)
}

const pendingFailure = "extension: incoming: %w"

type Incoming struct {
	extension *Extension
}

func NewIncoming(
	extension *Extension,
) *Incoming {
	return &Incoming{extension: extension}
}

func (i *Incoming) Pending(
	ctx context.Context,
) (
	entries []local.Entry,
	err error,
) {
	paths, err := i.extension.incoming.Files()
	if err != nil {
		return nil, fmt.Errorf(pendingFailure, err)
	}
	for _, path := range paths {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		entries = append(entries, i.entryOf(ctx, path))
	}
	return entries, nil
}

func (i *Incoming) entryOf(
	ctx context.Context,
	path string,
) local.Entry {
	if incoming.IsUninstallRequest(path) {
		return requestEntry(path)
	}
	unpacked, err := i.extension.unpacker.Inspect(ctx, path)
	if err != nil {
		return local.Entry{Path: path, Kind: local.QueuedPackage, Invalid: err}
	}
	return local.Entry{
		Path:    path,
		Kind:    local.QueuedPackage,
		ID:      unpacked.ID,
		Release: releaseOf(unpacked.Version, unpacked.Digest),
	}
}

func requestEntry(
	path string,
) (
	entry local.Entry,
) {
	entry.Path = path
	entry.Kind = local.QueuedUninstall
	request, err := incoming.ReadUninstallRequest(path)
	if err != nil {
		entry.Invalid = err
		return entry
	}
	entry.Release = releaseOf(request.Version, request.Digest)
	entry.ID, entry.Invalid = domain.NewExtensionID(request.ID)
	return entry
}

func releaseOf(
	version string,
	digest string,
) (
	release registry.Release,
) {
	release.Version = typed(release.Version, version)
	release.Digest = digest
	return release
}

func (i *Incoming) Discard(
	path string,
) error {
	return i.extension.incoming.Discard(path)
}

func (i *Incoming) Quarantine(
	path string,
) error {
	return i.extension.incoming.Quarantine(path)
}

func (i *Incoming) Changes(
	ctx context.Context,
) (
	changes <-chan struct{},
) {
	changes, err := i.extension.incoming.Watch(ctx)
	if err == nil {
		return changes
	}
	i.extension.logger.ErrorContext(ctx, "extension: watch incoming", "err", err)
	return closedChanges()
}

func closedChanges() (
	closed <-chan struct{},
) {
	ended := make(chan struct{})
	close(ended)
	return ended
}

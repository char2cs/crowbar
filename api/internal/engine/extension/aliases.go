package extension

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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

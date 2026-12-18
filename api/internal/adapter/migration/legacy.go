package migration

import (
	"context"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/data"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type (
	LegacySnapshot       = snapshot.Snapshot
	LegacyHome           = snapshot.Home
	LegacySources        = snapshot.Sources
	LegacyRow            = row.Row
	LegacyClass          = row.Class
	LegacyFate           = row.Fate
	LegacyChat           = chat.Chat
	LegacyRecords        = workspace.Records
	LegacyTreePlacements = placements.Tree
	LegacyFolderChats    = source.FolderChats
	LegacyDropSource     = source.Drop
	HandoffSources       = handoff.Sources
	HandoffLock          = handoffrecord.Lock
)

const (
	ClassChat             = row.ClassChat
	ClassDefaultCheckout  = row.ClassDefaultCheckout
	ClassDeletedWorkspace = row.ClassDeletedWorkspace
	ClassHomeWorkspace    = row.ClassHomeWorkspace
	ClassRepoOutsidePath  = row.ClassRepoOutsidePath
	ClassUserFolder       = row.ClassUserFolder
	FateDroppedOrphan     = row.FateDroppedOrphan
	FatePlaced            = row.FatePlaced
	FateRehungToRoot      = row.FateRehungToRoot
	StepSpaces            = step.Spaces
	StepFolders           = step.Folders
	StepThreads           = step.Threads
	StepSplitViewDB       = step.SplitViewDB
	StepThreadData        = step.ThreadData
	StepHandOff           = step.HandOff
	StepDrop              = step.Drop
)

func ReadLegacy(
	ctx context.Context,
	src LegacySources,
) (
	LegacySnapshot,
	error,
) {
	return snapshot.Read(ctx, src)
}

func NewLegacyEventPlacements(
	chatLogPath string,
	treeLogPath string,
) (
	tree LegacyTreePlacements,
) {
	return placements.NewEvent(chatLogPath, treeLogPath)
}

func NewLegacyStoreRecords(
	view *gormdb.DB,
	workspaces *gormdb.DB,
) (
	records LegacyRecords,
) {
	return source.NewRecords(view, workspaces)
}

func NewLegacyFolderChats() (
	chats *LegacyFolderChats,
) {
	return source.NewFolderChats()
}

func NewLegacyDropSource() (
	drop *LegacyDropSource,
) {
	return source.NewDrop()
}

func SpacesImpl(
	snapshots space.Source,
	destination space.Destination,
) (
	impl migrate.Impl,
) {
	return space.Impl(snapshots, destination)
}

func FoldersImpl(
	snapshots space.Source,
	chats ownership.Chats,
	destination folder.Destination,
) (
	impl migrate.Impl,
) {
	return folder.Impl(snapshots, chats, destination)
}

func PendingImpl(
	snapshots space.Source,
	chats ownership.Chats,
	destination pending.Destination,
	clock pending.Clock,
) (
	impl migrate.Impl,
) {
	return pending.Impl(snapshots, chats, destination, clock)
}

func ThreadsImpl(
	snapshots space.Source,
	chats ownership.Chats,
	destination thread.Destination,
) (
	impl migrate.Impl,
) {
	return thread.Impl(snapshots, chats, destination)
}

func SplitImpl() (
	impl migrate.Impl,
) {
	return split.Impl()
}

func ThreadDataImpl() (
	impl migrate.Impl,
) {
	return data.Impl()
}

func HandoffImpl(
	sources handoff.Sources,
) (
	impl migrate.Impl,
) {
	return handoff.Impl(sources)
}

func MoveImpl(
	snapshots space.Source,
	chats ownership.Chats,
	ledger move.Ledger,
	threads move.Threads,
) (
	impl migrate.Impl,
) {
	return move.Impl(snapshots, chats, ledger, threads)
}

func DropImpl(
	src drop.Source,
	destination drop.Destination,
) (
	impl migrate.Impl,
) {
	return drop.Impl(src, destination)
}

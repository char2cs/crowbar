package manifest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

type (
	Manifest           = document.Manifest
	Contributes        = document.Contributes
	Action             = document.Action
	AttachmentType     = document.AttachmentType
	BlockRenderer      = document.BlockRenderer
	Command            = document.Command
	Confirm            = document.Confirm
	FolderContribution = document.FolderContribution
	Grants             = document.Grants
	IconSource         = document.IconSource
	IDETab             = document.IDETab
	Input              = document.Input
	Modal              = document.Modal
	NewThreadOpen      = document.NewThreadOpen
	Opens              = document.Opens
	ProcessTemplate    = document.ProcessTemplate
	ScheduleEntry      = document.ScheduleEntry
	Setting            = document.Setting
	Sidebar            = document.Sidebar
	Tool               = document.Tool
	Use                = document.Use
	View               = document.View
	BadPackage         = refuse.BadPackage
	NeedsNewer         = world.NeedsNewer
)

const (
	FSRead            = document.FSRead
	FSReadWrite       = document.FSReadWrite
	AgentsStart       = document.AgentsStart
	SupportedManifest = world.SupportedManifest
	WorldName         = world.WorldName
	NeedsNewerReason  = world.NeedsNewerReason
)

var (
	ErrBadPackage = refuse.ErrBadPackage
	ErrNeedsNewer = world.ErrNeedsNewer
)

func InterfaceFile(
	reference string,
) string {
	return event.InterfaceFile(reference)
}

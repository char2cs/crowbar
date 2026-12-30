package manifest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/shortcut"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

type (
	Manifest           = document.Manifest
	Contributes        = document.Contributes
	Action             = action.Declaration
	AttachmentType     = page.AttachmentType
	BlockRenderer      = page.BlockRenderer
	Command            = action.Command
	Confirm            = action.Confirm
	FolderContribution = folder.Contribution
	Grants             = permission.Grants
	IconSource         = folder.IconSource
	IDETab             = page.IDETab
	Input              = action.Input
	Modal              = page.Modal
	NewThreadOpen      = open.NewThread
	Opens              = open.Targets
	ProcessTemplate    = permission.ProcessTemplate
	ScheduleEntry      = trigger.ScheduleEntry
	Setting            = setting.Declaration
	Sidebar            = page.Sidebar
	Tool               = action.Tool
	Use                = interop.Use
	View               = page.View
	Flow               = flow.Declaration
	FlowBadge          = flow.Badge
	Shortcut           = shortcut.Declaration
	Visibility         = visibility.List
	BadPackage         = refuse.BadPackage
	NeedsNewer         = world.NeedsNewer
)

const (
	FSRead            = permission.FSRead
	FSReadWrite       = permission.FSReadWrite
	AgentsStart       = permission.AgentsStart
	AgentsBackground  = permission.AgentsBackground
	ThreadsRead       = permission.ThreadsRead
	UseAny            = permission.UseAny
	SupportedManifest = world.SupportedManifest
	WorldName         = world.Name
	NeedsNewerReason  = world.NeedsNewerReason
)

var (
	ErrBadPackage = refuse.ErrBadPackage
	ErrNeedsNewer = world.ErrNeedsNewer
)

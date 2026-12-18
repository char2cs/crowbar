package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/trigger"
)

type (
	Action             = action.Declaration
	Confirm            = action.Confirm
	Input              = action.Input
	DirectoryInput     = action.DirectoryInput
	Opens              = open.Opens
	NewThreadOpen      = open.NewThreadOpen
	Command            = command.Declaration
	IDETab             = page.IDETab
	View               = page.View
	Sidebar            = page.Sidebar
	Modal              = page.Modal
	AttachmentType     = page.AttachmentType
	BlockRenderer      = page.BlockRenderer
	FolderContribution = folder.Contribution
	IconSource         = folder.IconSource
	Tool               = tool.Declaration
	Setting            = setting.Declaration
	Limits             = runtime.Limits
	Use                = interop.Use
	Events             = trigger.Events
	ScheduleEntry      = trigger.ScheduleEntry
	Grants             = permission.Grants
	ProcessTemplate    = permission.ProcessTemplate
)

const (
	GrantProcess = permission.GrantProcess
	GrantNet     = permission.GrantNet
	FSRead       = permission.FSRead
	FSReadWrite  = permission.FSReadWrite
	AgentsStart  = permission.AgentsStart
)

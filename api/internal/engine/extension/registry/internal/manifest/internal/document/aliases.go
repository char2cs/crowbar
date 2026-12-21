package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/invocation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
)

type (
	Action             = invocation.Declaration
	Confirm            = invocation.Confirm
	Input              = invocation.Input
	DirectoryInput     = invocation.DirectoryInput
	Opens              = open.Targets
	NewThreadOpen      = open.NewThread
	Command            = declaration.Command
	IDETab             = page.IDETab
	View               = page.View
	Sidebar            = page.Sidebar
	Modal              = page.Modal
	AttachmentType     = page.AttachmentType
	BlockRenderer      = page.BlockRenderer
	FolderContribution = folder.Contribution
	IconSource         = folder.IconSource
	Tool               = declaration.Tool
	Setting            = declaration.Setting
	Limits             = declaration.Limits
	Use                = declaration.Use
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

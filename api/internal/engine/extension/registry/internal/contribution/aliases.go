package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/trigger"
)

type (
	Action         = action.Declaration
	Confirm        = action.Confirm
	DirectoryInput = action.DirectoryInput
	AttachmentType = attachment.Type
	BlockRenderer  = attachment.BlockRenderer
	Command        = command.Declaration
	Folders        = folder.Contribution
	Flow           = flow.Declaration
	FlowBadge      = flow.Badge
	IconSource     = folder.IconSource
	Event          = interop.Event
	Function       = interop.Function
	Interface      = interop.Interface
	Modal          = modal.Declaration
	Opens          = open.Contribution
	NewThreadOpen  = open.NewThread
	IDETab         = page.IDETab
	View           = page.View
	Sidebar        = page.Sidebar
	Setting        = setting.Declaration
	Tool           = agent.Tool
	Events         = trigger.Events
	ScheduleEntry  = trigger.ScheduleEntry
	Set            = set.Contributions
	Entry          = set.Entry
	Offer          = read.Offer
	Package        = read.Package
	Snapshot       = catalog.Snapshot
	Catalog        = catalog.Collection
	Reader         = read.Loader
	Rejection      = check.Rejection
)

var ErrRejected = check.ErrRejected

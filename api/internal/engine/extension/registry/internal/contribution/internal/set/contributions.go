package set

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/convert"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/trigger"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Contributions struct {
	Folders         folder.Folders
	Decorations     []string
	Actions         []action.Declaration
	Handlers        []string
	Slots           []string
	Constraints     []string
	IDETabs         []page.IDETab
	Views           []page.View
	Sidebars        []page.Sidebar
	Modals          []modal.Declaration
	AttachmentTypes []attachment.Type
	BlockRenderers  []attachment.BlockRenderer
	Settings        []setting.Declaration
	SettingsPage    string
	Commands        []command.Declaration
	Tools           []agent.Tool
	Events          trigger.Events
	Schedule        []trigger.ScheduleEntry
}

func From(
	parsed manifest.Manifest,
) Contributions {
	declared := parsed.Contributes
	return Contributions{
		Folders:         folder.From(declared.Folders),
		Decorations:     declared.Decorations,
		Actions:         convert.Each(declared.Actions, action.From),
		Handlers:        declared.Handlers,
		Slots:           declared.Slots,
		Constraints:     declared.Constraints,
		IDETabs:         convert.Each(declared.IDETabs, page.IDETabFrom),
		Views:           convert.Each(declared.Views, page.ViewFrom),
		Sidebars:        convert.Each(declared.Sidebars, page.SidebarFrom),
		Modals:          convert.Each(declared.Modals, modal.From),
		AttachmentTypes: convert.Each(declared.AttachmentTypes, attachment.TypeFrom),
		BlockRenderers:  convert.Each(declared.BlockRenderers, attachment.RendererFrom),
		Settings:        convert.Each(declared.Settings, setting.From),
		SettingsPage:    declared.SettingsPage,
		Commands:        convert.Each(declared.Commands, command.From),
		Tools:           convert.Each(declared.Tools, agent.From),
		Events: trigger.Events{
			Subscribe:   parsed.Events.Subscribe,
			WatchIgnore: parsed.Events.WatchIgnore,
			Emit:        parsed.Events.Emit,
		},
		Schedule: convert.Each(parsed.Schedule, trigger.EntryFrom),
	}
}

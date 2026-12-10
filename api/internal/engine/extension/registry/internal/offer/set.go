package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func set(
	parsed manifest.Manifest,
) contribution.Set {
	declared := parsed.Contributes
	return contribution.Set{
		Folders:         folders(declared.Folders),
		Decorations:     declared.Decorations,
		Actions:         each(declared.Actions, action),
		Handlers:        declared.Handlers,
		Slots:           declared.Slots,
		Constraints:     declared.Constraints,
		IDETabs:         each(declared.IDETabs, ideTab),
		Views:           each(declared.Views, view),
		Sidebars:        each(declared.Sidebars, sidebar),
		Modals:          each(declared.Modals, modal),
		AttachmentTypes: each(declared.AttachmentTypes, attachmentType),
		BlockRenderers:  each(declared.BlockRenderers, blockRenderer),
		Settings:        each(declared.Settings, setting),
		SettingsPage:    declared.SettingsPage,
		Commands:        each(declared.Commands, command),
		Tools:           each(declared.Tools, contributedTool),
		Events: contribution.Events{
			Subscribe:   parsed.Events.Subscribe,
			WatchIgnore: parsed.Events.WatchIgnore,
			Emit:        parsed.Events.Emit,
		},
		Schedule: each(parsed.Schedule, scheduleEntry),
	}
}

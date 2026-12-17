package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Set struct {
	Folders         Folders
	Decorations     []string
	Actions         []Action
	Handlers        []string
	Slots           []string
	Constraints     []string
	IDETabs         []IDETab
	Views           []View
	Sidebars        []Sidebar
	Modals          []Modal
	AttachmentTypes []AttachmentType
	BlockRenderers  []BlockRenderer
	Settings        []Setting
	SettingsPage    string
	Commands        []Command
	Tools           []Tool
	Events          Events
	Schedule        []ScheduleEntry
}

func set(
	parsed manifest.Manifest,
) Set {
	declared := parsed.Contributes
	return Set{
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
		Events: Events{
			Subscribe:   parsed.Events.Subscribe,
			WatchIgnore: parsed.Events.WatchIgnore,
			Emit:        parsed.Events.Emit,
		},
		Schedule: each(parsed.Schedule, scheduleEntry),
	}
}

package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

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

func folders(
	declared manifest.FolderContribution,
) Folders {
	return Folders{
		Owner:       declared.Owner,
		Rename:      declared.Rename,
		Icon:        declared.Icon,
		IconSources: each(declared.IconSources, iconSource),
		Remove:      declared.Remove,
	}
}

func iconSource(
	declared manifest.IconSource,
) IconSource {
	return IconSource{ID: declared.ID, Label: declared.Label, Icon: declared.Icon}
}

func opens(
	declared *manifest.Opens,
) *Opens {
	if declared == nil {
		return nil
	}
	return &Opens{
		Modal:     declared.Modal,
		OnClose:   declared.OnClose,
		When:      declared.When,
		NewThread: newThread(declared.NewThread),
		IDETab:    declared.IDETab,
		Sidebar:   declared.Sidebar,
	}
}

func newThread(
	declared *manifest.NewThreadOpen,
) *NewThreadOpen {
	if declared == nil {
		return nil
	}
	return &NewThreadOpen{Mode: declared.Mode}
}

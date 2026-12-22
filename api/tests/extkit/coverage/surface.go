package coverage

import (
	"slices"
	"strings"
)

const (
	keySurface      = "surface"
	keyPlacement    = "placement"
	keyFor          = "for"
	keyKeybinding   = "keybinding"
	surfaceRow      = "row"
	surfaceSpace    = "space"
	surfaceComposer = "composer"
	placementHover  = "hover"
	placementMenu   = "menu"
	viewForFolder   = "folder"
	viewForThread   = "thread"
	constraintMove  = "move"
	constraintWrite = "file-write"
	slotFooter      = "new-thread.footer"
	shellMenuCall   = "popShellMenu"
	pageRequestCall = "request("
	upsertCall      = "folders::upsert"
	storageCall     = "storage::set"
)

type coverageSurface struct {
	name      string
	exercised func(coverageSample) bool
}

func surfaces() []coverageSurface {
	return []coverageSurface{
		{"folder style and state", guestCalls(upsertCall)},
		{"owned folders", func(s coverageSample) bool { return s.manifest.Contributes.Folders.Owner }},
		{"storage", guestCalls(storageCall)},
		{"row.subtitle", decorates("row.subtitle")},
		{"row.badges", decorates("row.badges")},
		{"thread-header.chips", decorates("thread-header.chips")},
		{"thread.notices", decorates("thread.notices")},
		{"row.actions hover", acts(surfaceRow, placementHover)},
		{"row.actions context menu", acts(surfaceRow, placementMenu)},
		{"space.actions", acts(surfaceSpace, placementMenu)},
		{"composer.actions", acts(surfaceComposer, placementMenu)},
		{"modals", func(s coverageSample) bool { return len(s.manifest.Contributes.Modals) > 0 }},
		{"constraints", constrains},
		{"new-thread.footer", func(s coverageSample) bool { return slices.Contains(s.manifest.Contributes.Slots, slotFooter) }},
		{"attachment-types", func(s coverageSample) bool { return len(s.manifest.Contributes.AttachmentTypes) > 0 }},
		{"block-renderers", func(s coverageSample) bool { return len(s.manifest.Contributes.BlockRenderers) > 0 }},
		{"sidebars", func(s coverageSample) bool { return len(s.manifest.Contributes.Sidebars) > 0 }},
		{"ide-tabs", func(s coverageSample) bool { return len(s.manifest.Contributes.IDETabs) > 0 }},
		{"views for folder", views(viewForFolder)},
		{"views for thread", views(viewForThread)},
		{"commands", func(s coverageSample) bool { return len(s.manifest.Contributes.Commands) > 0 }},
		{"keybindings", keyBound},
		{"settings", func(s coverageSample) bool { return len(s.manifest.Contributes.Settings) > 0 }},
		{"agent tools", func(s coverageSample) bool { return len(s.manifest.Contributes.Tools) > 0 }},
		{"events subscribed", func(s coverageSample) bool { return len(s.manifest.Events.Subscribe) > 0 }},
		{"events emitted", func(s coverageSample) bool { return len(s.manifest.Events.Emit) > 0 }},
		{"interop provides", func(s coverageSample) bool { return len(s.manifest.Provides) > 0 }},
		{"interop uses", func(s coverageSample) bool { return len(s.manifest.Uses) > 0 }},
		{"page requests", pageCalls(pageRequestCall)},
		{"shell menu from a page", pageCalls(shellMenuCall)},
	}
}

func guestCalls(
	call string,
) func(coverageSample) bool {
	return func(sample coverageSample) bool { return strings.Contains(sample.guest, call) }
}

func pageCalls(
	call string,
) func(coverageSample) bool {
	return func(sample coverageSample) bool { return strings.Contains(sample.ui, call) }
}

func decorates(
	name string,
) func(coverageSample) bool {
	return func(sample coverageSample) bool {
		return slices.Contains(sample.manifest.Contributes.Decorations, name)
	}
}

func acts(
	surface string,
	placement string,
) func(coverageSample) bool {
	return func(sample coverageSample) bool {
		return slices.ContainsFunc(sample.manifest.Contributes.Actions, func(action map[string]any) bool {
			return action[keySurface] == surface && action[keyPlacement] == placement
		})
	}
}

func views(
	target string,
) func(coverageSample) bool {
	return func(sample coverageSample) bool {
		return slices.ContainsFunc(sample.manifest.Contributes.Views, func(view map[string]any) bool {
			return view[keyFor] == target
		})
	}
}

func constrains(
	sample coverageSample,
) bool {
	held := sample.manifest.Contributes.Constraints
	return slices.Contains(held, constraintMove) && slices.Contains(held, constraintWrite)
}

func keyBound(
	sample coverageSample,
) bool {
	return slices.ContainsFunc(sample.manifest.Contributes.Commands, func(command map[string]any) bool {
		_, bound := command[keyKeybinding]
		return bound
	})
}

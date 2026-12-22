package view

import (
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	kindFolder          = "folder"
	kindDecoration      = "decoration"
	kindAction          = "action"
	kindIDETab          = "ide-tab"
	kindView            = "view"
	kindSidebar         = "sidebar"
	kindModal           = "modal"
	kindAttachmentType  = "attachment-type"
	kindBlockRenderer   = "block-renderer"
	kindSetting         = "setting"
	kindSettingPage     = "setting-page"
	kindCommand         = "command"
	folderOwnerTitle    = "owner"
	declaredAddCapacity = 8
)

func Adds(
	declared registry.Set,
) (
	adds []extensionview.Add,
) {
	adds = make([]extensionview.Add, 0, declaredAddCapacity)
	if declared.Folders.Owner {
		adds = append(adds, extensionview.Add{Kind: kindFolder, Title: folderOwnerTitle})
	}
	for _, name := range declared.Decorations {
		adds = append(adds, extensionview.Add{Kind: kindDecoration, Title: name})
	}
	for _, item := range declared.Actions {
		adds = append(adds, extensionview.Add{Kind: kindAction, Title: item.Label})
	}
	for _, item := range declared.IDETabs {
		adds = append(adds, extensionview.Add{Kind: kindIDETab, Title: item.Title})
	}
	for _, item := range declared.Views {
		adds = append(adds, extensionview.Add{Kind: kindView, Title: item.ID})
	}
	for _, item := range declared.Sidebars {
		adds = append(adds, extensionview.Add{Kind: kindSidebar, Title: item.Title})
	}
	for _, item := range declared.Modals {
		adds = append(adds, extensionview.Add{Kind: kindModal, Title: item.Title})
	}
	for _, item := range declared.Commands {
		adds = append(adds, extensionview.Add{Kind: kindCommand, Title: item.Title})
	}
	for _, item := range declared.AttachmentTypes {
		adds = append(adds, extensionview.Add{Kind: kindAttachmentType, Title: item.Title})
	}
	for _, item := range declared.BlockRenderers {
		adds = append(adds, extensionview.Add{Kind: kindBlockRenderer, Title: item.Lang})
	}
	for _, item := range declared.Settings {
		adds = append(adds, extensionview.Add{Kind: kindSetting, Title: item.Title})
	}
	if declared.SettingsPage != "" {
		adds = append(adds, extensionview.Add{Kind: kindSettingPage, Title: declared.SettingsPage})
	}
	return adds
}

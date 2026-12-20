package installation

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func viewOf(
	record *registry.Record,
	entry registry.Entry,
) (
	view model.ExtensionView,
) {
	view = model.ExtensionView{
		ID:        record.ID.String(),
		Desired:   string(record.Desired),
		State:     string(record.State),
		Reason:    record.Reason,
		Version:   record.Current.Version.String(),
		Digest:    record.Current.Digest,
		InstallID: record.InstallID,
		Author:    entry.Author,
		Adds:      addsOf(entry.Contributions),
		Tools:     toolsOf(entry.Contributions.Tools),
	}
	if record.Staged != nil {
		view.StagedVersion = record.Staged.Version.String()
	}
	return view
}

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

func addsOf(
	declared registry.Set,
) (
	adds []model.ExtensionAdd,
) {
	adds = make([]model.ExtensionAdd, 0, declaredAddCapacity)
	if declared.Folders.Owner {
		adds = append(adds, model.ExtensionAdd{Kind: kindFolder, Title: folderOwnerTitle})
	}
	for _, name := range declared.Decorations {
		adds = append(adds, model.ExtensionAdd{Kind: kindDecoration, Title: name})
	}
	for _, item := range declared.Actions {
		adds = append(adds, model.ExtensionAdd{Kind: kindAction, Title: item.Label})
	}
	for _, item := range declared.IDETabs {
		adds = append(adds, model.ExtensionAdd{Kind: kindIDETab, Title: item.Title})
	}
	for _, item := range declared.Views {
		adds = append(adds, model.ExtensionAdd{Kind: kindView, Title: item.ID})
	}
	for _, item := range declared.Sidebars {
		adds = append(adds, model.ExtensionAdd{Kind: kindSidebar, Title: item.Title})
	}
	for _, item := range declared.Modals {
		adds = append(adds, model.ExtensionAdd{Kind: kindModal, Title: item.Title})
	}
	for _, item := range declared.Commands {
		adds = append(adds, model.ExtensionAdd{Kind: kindCommand, Title: item.Title})
	}
	for _, item := range declared.AttachmentTypes {
		adds = append(adds, model.ExtensionAdd{Kind: kindAttachmentType, Title: item.Title})
	}
	for _, item := range declared.BlockRenderers {
		adds = append(adds, model.ExtensionAdd{Kind: kindBlockRenderer, Title: item.Lang})
	}
	for _, item := range declared.Settings {
		adds = append(adds, model.ExtensionAdd{Kind: kindSetting, Title: item.Title})
	}
	if declared.SettingsPage != "" {
		adds = append(adds, model.ExtensionAdd{Kind: kindSettingPage, Title: declared.SettingsPage})
	}
	return adds
}

func toolsOf(
	declared []registry.Tool,
) (
	tools []model.ExtensionTool,
) {
	tools = make([]model.ExtensionTool, 0, len(declared))
	for _, item := range declared {
		tools = append(tools, model.ExtensionTool{Name: item.Name, Description: item.Description})
	}
	return tools
}

package contribution

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func entryViewOf(
	entry registry.Entry,
) (
	view model.ExtensionContributionsView,
) {
	set := entry.Contributions
	view = model.ExtensionContributionsView{
		ID:           entry.ID,
		Name:         entry.Name,
		UIDigest:     entry.UIDigest,
		IDETabs:      make([]model.ContributionIDETab, 0, len(set.IDETabs)),
		Views:        make([]model.ContributionView, 0, len(set.Views)),
		Modals:       make([]model.ContributionModal, 0, len(set.Modals)),
		Commands:     make([]model.ContributionCommand, 0, len(set.Commands)),
		Actions:      make([]model.ContributionAction, 0, len(set.Actions)),
		Slots:        append([]string{}, set.Slots...),
		Folders:      foldersViewOf(set.Folders),
		Settings:     make([]model.ContributionSetting, 0, len(set.Settings)),
		SettingsPage: set.SettingsPage,
	}
	for _, setting := range set.Settings {
		view.Settings = append(view.Settings, model.ContributionSetting(setting))
	}
	for _, tab := range set.IDETabs {
		view.IDETabs = append(view.IDETabs, model.ContributionIDETab(tab))
	}
	for _, held := range set.Views {
		view.Views = append(view.Views, model.ContributionView(held))
	}
	for _, modal := range set.Modals {
		view.Modals = append(view.Modals, model.ContributionModal{
			ID: modal.ID, Title: modal.Title, Entry: modal.Entry, Size: modal.Size,
			Params: append([]string{}, modal.Params...),
		})
	}
	for _, command := range set.Commands {
		view.Commands = append(view.Commands, model.ContributionCommand{
			ID: command.ID, Title: command.Title, When: command.When,
			Keybinding: command.Keybinding, Opens: opensViewOf(command.Opens),
		})
	}
	for _, action := range set.Actions {
		view.Actions = append(view.Actions, actionViewOf(action))
	}
	return view
}

func foldersViewOf(
	folders registry.Folders,
) (
	view model.ContributionFolders,
) {
	view = model.ContributionFolders{
		Owner: folders.Owner, Rename: folders.Rename, Icon: folders.Icon, Remove: folders.Remove,
		IconSources: make([]model.ContributionIconSource, 0, len(folders.IconSources)),
	}
	for _, source := range folders.IconSources {
		view.IconSources = append(view.IconSources, model.ContributionIconSource(source))
	}
	return view
}

func actionViewOf(
	action registry.Action,
) (
	view model.ContributionAction,
) {
	view = model.ContributionAction{
		ID: action.ID, Surface: action.Surface, Placement: action.Placement,
		Label: action.Label, Icon: action.Icon, Tooltip: action.Tooltip,
		Order: action.Order, Parent: action.Parent, On: action.On,
		Hold: action.Hold, Retry: action.Retry, Opens: opensViewOf(action.Opens),
	}
	if action.Input != nil {
		input := model.ContributionDirectoryInput(*action.Input)
		view.Input = &input
	}
	if action.Confirm != nil {
		confirm := model.ContributionConfirm(*action.Confirm)
		view.Confirm = &confirm
	}
	return view
}

func opensViewOf(
	opens *registry.Opens,
) (
	view *model.ContributionOpens,
) {
	if opens == nil {
		return nil
	}
	view = &model.ContributionOpens{
		Modal: opens.Modal, OnClose: opens.OnClose, When: opens.When,
		IDETab: opens.IDETab, Sidebar: opens.Sidebar,
	}
	if opens.NewThread != nil {
		view.NewThread = &model.ContributionNewThread{Mode: opens.NewThread.Mode}
	}
	return view
}

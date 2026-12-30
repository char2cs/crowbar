package contribution

import (
	"github.com/char2cs/crowbar/api/internal/app/model/actionview"
	"github.com/char2cs/crowbar/api/internal/app/model/actionview/prompt"
	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func entryViewOf(
	entry registry.Entry,
) (
	view contributioncatalog.Extension,
) {
	set := entry.Contributions
	view = contributioncatalog.Extension{
		ID:                  entry.ID,
		Name:                entry.Name,
		UIDigest:            entry.UIDigest,
		IDETabs:             make([]contributionview.IDETab, 0, len(set.IDETabs)),
		Sidebars:            make([]contributioncatalog.Sidebar, 0, len(set.Sidebars)),
		Views:               make([]contributionview.View, 0, len(set.Views)),
		Modals:              make([]contributionview.Modal, 0, len(set.Modals)),
		Commands:            make([]actionview.Command, 0, len(set.Commands)),
		Flows:               make([]newthread.Flow, 0, len(set.Flows)),
		Shortcuts:           make([]contributionview.Shortcut, 0, len(set.Shortcuts)),
		Actions:             make([]actionview.Action, 0, len(set.Actions)),
		Slots:               append([]string{}, set.Slots...),
		Folders:             foldersViewOf(set.Folders),
		SettingsDeclaration: contributioncatalog.SettingsDeclarationOf(set.Settings, set.SettingsPage),
	}
	for _, tab := range set.IDETabs {
		shown := contributionview.IDETab(tab)
		shown.When = append([]string{}, tab.When...)
		view.IDETabs = append(view.IDETabs, shown)
	}
	for _, sidebar := range set.Sidebars {
		view.Sidebars = append(view.Sidebars, contributioncatalog.Sidebar(sidebar))
	}
	for _, held := range set.Views {
		view.Views = append(view.Views, contributionview.View(held))
	}
	for _, modal := range set.Modals {
		view.Modals = append(view.Modals, contributionview.Modal{
			ID: modal.ID, Title: modal.Title, Entry: modal.Entry, Size: modal.Size,
			Params: append([]string{}, modal.Params...),
		})
	}
	for _, command := range set.Commands {
		view.Commands = append(view.Commands, actionview.Command{
			ID: command.ID, Title: command.Title, Icon: command.Icon,
			When:       append([]string{}, command.When...),
			Keybinding: command.Keybinding, Opens: opensViewOf(command.Opens),
		})
	}
	for _, flow := range set.Flows {
		view.Flows = append(view.Flows, flowViewOf(flow))
	}
	for _, shortcut := range set.Shortcuts {
		view.Shortcuts = append(view.Shortcuts, contributionview.Shortcut{
			When: append([]string{}, shortcut.When...), Show: append([]string{}, shortcut.Show...),
		})
	}
	for _, action := range set.Actions {
		view.Actions = append(view.Actions, actionViewOf(action))
	}
	return view
}

func flowViewOf(
	flow registry.Flow,
) (
	view newthread.Flow,
) {
	view = newthread.Flow{ID: flow.ID, Question: flow.Question, Submit: flow.Submit != ""}
	if flow.Badge != nil {
		badge := newthread.Badge(*flow.Badge)
		view.Badge = &badge
	}
	return view
}

func foldersViewOf(
	folders registry.Folders,
) (
	view contributionview.Folders,
) {
	view = contributionview.Folders{
		Owner: folders.Owner, Rename: folders.Rename, Icon: folders.Icon, Remove: folders.Remove,
		IconSources: make([]contributionview.IconSource, 0, len(folders.IconSources)),
	}
	for _, source := range folders.IconSources {
		view.IconSources = append(view.IconSources, contributionview.IconSource(source))
	}
	return view
}

func actionViewOf(
	action registry.Action,
) (
	view actionview.Action,
) {
	view = actionview.Action{
		ID: action.ID, Surface: action.Surface, Placement: action.Placement,
		Label: action.Label, Icon: action.Icon, Tooltip: action.Tooltip,
		Order: action.Order, Parent: action.Parent, On: action.On,
		Hold: action.Hold, Retry: action.Retry, Opens: opensViewOf(action.Opens),
	}
	if action.Input != nil {
		directory := prompt.Directory(*action.Input)
		view.Input = &prompt.Input{Directory: &directory}
	}
	if action.Confirm != nil {
		confirm := actionview.Confirm(*action.Confirm)
		view.Confirm = &confirm
	}
	return view
}

func opensViewOf(
	opens *registry.Opens,
) (
	view *actionview.Opens,
) {
	if opens == nil {
		return nil
	}
	view = &actionview.Opens{
		Modal: opens.Modal, OnClose: opens.OnClose, When: opens.When,
		IDETab: opens.IDETab, Sidebar: opens.Sidebar, Command: opens.Command,
	}
	if opens.NewThread != nil {
		view.NewThread = &actionview.NewThread{Mode: opens.NewThread.Mode, Flow: opens.NewThread.Flow}
	}
	return view
}

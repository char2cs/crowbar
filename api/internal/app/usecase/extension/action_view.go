package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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

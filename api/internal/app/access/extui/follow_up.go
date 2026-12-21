package extui

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func followUpOf(
	then *wittypes.FollowUp,
) (
	view *model.ActionFollowUp,
) {
	if then == nil {
		return nil
	}
	switch f := (*then).(type) {
	case wittypes.FollowUpOpenIdeTab:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenIDETab, Tab: f.Value.F0, Params: paramsOf(f.Value.F1)}
	case wittypes.FollowUpOpenThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenThread, Thread: f.Value}
	case wittypes.FollowUpEnterFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpEnterFolder, Folder: f.Value}
	case wittypes.FollowUpRevealFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpRevealFolder, Folder: f.Value}
	case wittypes.FollowUpShowPanel:
		return &model.ActionFollowUp{Kind: model.FollowUpShowPanel, Panel: f.Value}
	case wittypes.FollowUpOpenNewThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenNewThread, Parent: f.Value.Parent, Mode: f.Value.Mode}
	case wittypes.FollowUpAttach:
		return &model.ActionFollowUp{Kind: model.FollowUpAttach, AttachmentType: f.Value.F0, Blob: f.Value.F1}
	}
	return nil
}

func paramsOf(
	pairs []witabi.Tuple2[string, string],
) (
	params []model.ActionFollowUpParam,
) {
	for _, pair := range pairs {
		params = append(params, model.ActionFollowUpParam{ID: pair.F0, Value: pair.F1})
	}
	return params
}

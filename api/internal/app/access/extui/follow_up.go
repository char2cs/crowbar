package extui

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func followUpOf(
	then *runtime.FollowUp,
) (
	view *model.ActionFollowUp,
) {
	if then == nil {
		return nil
	}
	switch f := (*then).(type) {
	case runtime.FollowUpOpenIdeTab:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenIDETab, Tab: f.Value.F0, Params: paramsOf(f.Value.F1)}
	case runtime.FollowUpOpenThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenThread, Thread: f.Value}
	case runtime.FollowUpEnterFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpEnterFolder, Folder: f.Value}
	case runtime.FollowUpRevealFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpRevealFolder, Folder: f.Value}
	case runtime.FollowUpShowPanel:
		return &model.ActionFollowUp{Kind: model.FollowUpShowPanel, Panel: f.Value}
	case runtime.FollowUpOpenNewThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenNewThread, Parent: f.Value.Parent, Mode: f.Value.Mode}
	case runtime.FollowUpAttach:
		return &model.ActionFollowUp{Kind: model.FollowUpAttach, AttachmentType: f.Value.F0, Blob: f.Value.F1}
	}
	return nil
}

func paramsOf(
	pairs []runtime.Tuple2[string, string],
) (
	params []model.ActionFollowUpParam,
) {
	for _, pair := range pairs {
		params = append(params, model.ActionFollowUpParam{ID: pair.F0, Value: pair.F1})
	}
	return params
}

package extui

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func followUpOf(
	then *wit.FollowUp,
) (
	view *model.ActionFollowUp,
) {
	if then == nil {
		return nil
	}
	switch f := (*then).(type) {
	case wit.FollowUpOpenIdeTab:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenIDETab, Tab: f.Value.F0, Params: paramsOf(f.Value.F1)}
	case wit.FollowUpOpenThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenThread, Thread: f.Value}
	case wit.FollowUpEnterFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpEnterFolder, Folder: f.Value}
	case wit.FollowUpRevealFolder:
		return &model.ActionFollowUp{Kind: model.FollowUpRevealFolder, Folder: f.Value}
	case wit.FollowUpShowPanel:
		return &model.ActionFollowUp{Kind: model.FollowUpShowPanel, Panel: f.Value}
	case wit.FollowUpOpenNewThread:
		return &model.ActionFollowUp{Kind: model.FollowUpOpenNewThread, Parent: f.Value.Parent, Mode: f.Value.Mode}
	case wit.FollowUpAttach:
		return &model.ActionFollowUp{Kind: model.FollowUpAttach, AttachmentType: f.Value.F0, Blob: f.Value.F1}
	}
	return nil
}

func paramsOf(
	pairs []wit.Tuple2[string, string],
) (
	params []model.ActionFollowUpParam,
) {
	for _, pair := range pairs {
		params = append(params, model.ActionFollowUpParam{ID: pair.F0, Value: pair.F1})
	}
	return params
}

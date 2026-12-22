package extui

import (
	"github.com/char2cs/crowbar/api/internal/app/model/followupview"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func followUpOf(
	then *wittypes.FollowUp,
) (
	view *followupview.View,
) {
	if then == nil {
		return nil
	}
	switch f := (*then).(type) {
	case wittypes.FollowUpOpenIdeTab:
		return &followupview.View{Kind: followupview.OpenIDETab, Tab: f.Value.F0, Params: paramsOf(f.Value.F1)}
	case wittypes.FollowUpOpenThread:
		return &followupview.View{Kind: followupview.OpenThread, Thread: f.Value}
	case wittypes.FollowUpEnterFolder:
		return &followupview.View{Kind: followupview.EnterFolder, Folder: f.Value}
	case wittypes.FollowUpRevealFolder:
		return &followupview.View{Kind: followupview.RevealFolder, Folder: f.Value}
	case wittypes.FollowUpShowPanel:
		return &followupview.View{Kind: followupview.ShowPanel, Panel: f.Value}
	case wittypes.FollowUpOpenNewThread:
		return &followupview.View{Kind: followupview.OpenNewThread, Parent: f.Value.Parent, Mode: f.Value.Mode}
	case wittypes.FollowUpAttach:
		return &followupview.View{Kind: followupview.Attach, AttachmentType: f.Value.F0, Blob: f.Value.F1}
	}
	return nil
}

func paramsOf(
	pairs []witabi.Tuple2[string, string],
) (
	params []followupview.ParamView,
) {
	for _, pair := range pairs {
		params = append(params, followupview.ParamView{ID: pair.F0, Value: pair.F1})
	}
	return params
}

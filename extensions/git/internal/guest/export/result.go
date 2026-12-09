package export

import (
	"maps"
	"slices"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func encodeActionResult(result guest.ActionResult) (encoded types.ActionResult) {
	encoded = types.ActionResult{Value: types.JSON(result.Value), Then: cm.None[types.FollowUp]()}
	if result.Then != nil {
		encoded.Then = cm.Some(encodeFollowUp(*result.Then))
	}
	return encoded
}

func encodeFollowUp(followUp guest.FollowUp) types.FollowUp {
	switch followUp.Kind {
	case guest.FollowOpenIDETab:
		return types.FollowUpOpenIdeTab(cm.Tuple[string, cm.List[[2]string]]{F0: followUp.Target, F1: encodePairs(followUp.Params)})
	case guest.FollowOpenThread:
		return types.FollowUpOpenThread(followUp.Target)
	case guest.FollowEnterFolder:
		return types.FollowUpEnterFolder(followUp.Target)
	case guest.FollowRevealFolder:
		return types.FollowUpRevealFolder(followUp.Target)
	case guest.FollowOpenNewThread:
		return types.FollowUpOpenNewThread(types.NewThreadOpen{Parent: types.FolderKey(followUp.Target), Mode: followUp.Value})
	case guest.FollowAttach:
		return types.FollowUpAttach([2]string{followUp.Target, followUp.Value})
	case guest.FollowShowPanel:
		return types.FollowUpShowPanel(followUp.Target)
	}
	return types.FollowUpShowPanel(followUp.Target)
}

func encodePairs(pairs map[string]string) cm.List[[2]string] {
	encoded := make([][2]string, 0, len(pairs))
	for _, key := range slices.Sorted(maps.Keys(pairs)) {
		encoded = append(encoded, [2]string{key, pairs[key]})
	}
	return cm.ToList(encoded)
}

func encodeToolOutcome(outcome guest.ToolOutcome) types.ToolOutcome {
	if outcome.WaitID != "" {
		return types.ToolOutcomePending(outcome.WaitID)
	}
	images := make([]cm.Tuple[string, cm.List[uint8]], 0, len(outcome.Result.Images))
	for _, image := range outcome.Result.Images {
		images = append(images, cm.Tuple[string, cm.List[uint8]]{F0: image.Name, F1: cm.ToList(image.Data)})
	}
	return types.ToolOutcomeDone(types.ToolResult{
		Text:    outcome.Result.Text,
		Images:  cm.ToList(images),
		IsError: outcome.Result.IsError,
	})
}

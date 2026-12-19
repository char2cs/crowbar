package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

func spawnInput(
	in launch.SpawnInput,
) (
	out lifecycle.SpawnInput,
) {
	out = lifecycle.SpawnInput{
		RunnerID:      in.RunnerID,
		FinalSteps:    in.FinalSteps,
		Conversation:  in.Conversation,
		Resuming:      in.Resuming,
		PromptMessage: in.PromptMessage,
		MoveNote:      in.MoveNote,
	}
	if in.Launch != nil {
		launch := lifecycle.SpawnLaunch(*in.Launch)
		out.Launch = &launch
	}
	if in.Selection != nil {
		out.Selection = &selection.Selection{Model: in.Selection.Model, Effort: in.Selection.Effort}
	}
	return out
}

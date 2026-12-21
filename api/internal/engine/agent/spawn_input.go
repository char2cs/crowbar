package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func spawnInput(
	in delivery.SpawnInput,
) (
	out launch.SpawnInput,
) {
	out = launch.SpawnInput{
		RunnerID:      in.RunnerID,
		FinalSteps:    in.FinalSteps,
		Conversation:  in.Conversation,
		Resuming:      in.Resuming,
		PromptMessage: in.PromptMessage,
		MoveNote:      in.MoveNote,
	}
	if in.Launch != nil {
		launch := launch.SpawnLaunch(*in.Launch)
		out.Launch = &launch
	}
	if in.Selection != nil {
		out.Selection = &selection.Selection{Model: in.Selection.Model, Effort: in.Selection.Effort}
	}
	return out
}

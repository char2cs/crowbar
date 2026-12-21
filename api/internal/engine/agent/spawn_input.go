package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

func spawnInput(
	in delivery.SpawnInput,
) (
	out step.Input,
) {
	out = step.Input{
		RunnerID:      in.RunnerID,
		FinalSteps:    in.FinalSteps,
		Conversation:  in.Conversation,
		Resuming:      in.Resuming,
		PromptMessage: in.PromptMessage,
		MoveNote:      in.MoveNote,
	}
	if in.Launch != nil {
		launch := delivery.SessionLaunch(*in.Launch)
		out.Launch = &launch
	}
	if in.Selection != nil {
		out.Selection = &selection.Selection{Model: in.Selection.Model, Effort: in.Selection.Effort}
	}
	return out
}

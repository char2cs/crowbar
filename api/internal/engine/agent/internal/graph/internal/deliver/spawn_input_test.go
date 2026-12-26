package deliver_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
)

func TestSpawnInput_ConvertsThePromptInputToTheLifecycleInput(t *testing.T) {
	steps := []spawn.Step{{Verb: "pass_arg"}}
	tests := []struct {
		name string
		in   delivery.SpawnInput
		want step.Input
	}{
		{"empty", delivery.SpawnInput{}, step.Input{}},
		{
			"full",
			delivery.SpawnInput{
				RunnerID: "r1", Launch: &delivery.SessionLaunch{ResumeID: "s1", RelayID: "relay", AfterLoss: true},
				FinalSteps: steps, Conversation: "c", Resuming: true, PromptMessage: "p", MoveNote: "m",
				Selection: &chat.Selection{Model: "m1", Effort: "high"},
			},
			step.Input{
				RunnerID: "r1", Launch: &delivery.SessionLaunch{ResumeID: "s1", RelayID: "relay", AfterLoss: true},
				FinalSteps: steps, Conversation: "c", Resuming: true, PromptMessage: "p", MoveNote: "m",
				Selection: &selection.Selection{Model: "m1", Effort: "high"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, deliver.SpawnInput(tt.in))
		})
	}
}

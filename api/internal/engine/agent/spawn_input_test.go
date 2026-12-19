package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

func TestSpawnInput_ConvertsThePromptInputToTheLifecycleInput(t *testing.T) {
	steps := []spawn.Step{{Verb: "pass_arg"}}
	tests := []struct {
		name string
		in   launch.SpawnInput
		want lifecycle.SpawnInput
	}{
		{"empty", launch.SpawnInput{}, lifecycle.SpawnInput{}},
		{
			"full",
			launch.SpawnInput{
				RunnerID: "r1", Launch: &launch.SessionLaunch{ResumeID: "s1", RelayID: "relay", AfterLoss: true},
				FinalSteps: steps, Conversation: "c", Resuming: true, PromptMessage: "p", MoveNote: "m",
				Selection: &domain.ChatSelection{Model: "m1", Effort: "high"},
			},
			lifecycle.SpawnInput{
				RunnerID: "r1", Launch: &lifecycle.SpawnLaunch{ResumeID: "s1", RelayID: "relay", AfterLoss: true},
				FinalSteps: steps, Conversation: "c", Resuming: true, PromptMessage: "p", MoveNote: "m",
				Selection: &selection.Selection{Model: "m1", Effort: "high"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, agent.SpawnInput(tt.in))
		})
	}
}

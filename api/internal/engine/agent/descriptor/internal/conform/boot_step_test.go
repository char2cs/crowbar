package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestBootStep_ACLIThatDiesAtBootFails(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "crash_at_boot", turn: true})

	boot := stepNamed(t, report, "tui_boot")

	assert.Equal(t, conform.StatusFail, boot.Status)
	assert.Contains(t, boot.Detail, "exited 3")
	assert.Contains(t, boot.Detail, "config is corrupt", "the CLI's own last words are shown")
	assert.False(t, report.OK())
	assert.NotContains(t, statuses(report), "hooks")
}

func TestBootStep_ATrustPromptParksTheRunWithoutAnsweringIt(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "trust_prompt", turn: true})

	got := statuses(report)

	assert.Equal(t, conform.StatusWarn, got["tui_boot"])
	assert.Equal(t, conform.StatusSkip, got["hooks"])
	assert.Equal(t, conform.StatusSkip, got["turn"])
	assert.Equal(t, conform.StatusWarn, got["resume_unknown"])
	assert.Contains(t, stepNamed(t, report, "tui_boot").Detail, "workspace_trust")
	assert.True(t, report.OK(), "a parked prompt is reported, not failed")
}

func TestBootStep_ABootWithNoBlockingPromptPasses(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "quiet_boot"})

	step := stepNamed(t, report, "tui_boot")

	assert.Equal(t, conform.StatusPass, step.Status)
	assert.Contains(t, step.Detail, "with no blocking prompt")
	assert.Positive(t, step.Elapsed)
}

package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestBootStep_ACLIThatDiesAtBootFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "crash_at_boot", Turn: true})

	boot := StepNamed(t, report, "tui_boot")

	assert.Equal(t, step.StatusFail, boot.Status)
	assert.Contains(t, boot.Detail, "exited 3")
	assert.Contains(t, boot.Detail, "config is corrupt", "the CLI's own last words are shown")
	assert.False(t, report.OK())
	assert.NotContains(t, Statuses(report), "hooks")
}

func TestBootStep_ATrustPromptParksTheRunWithoutAnsweringIt(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "trust_prompt", Turn: true})

	got := Statuses(report)

	assert.Equal(t, step.StatusWarn, got["tui_boot"])
	assert.Equal(t, step.StatusSkip, got["hooks"])
	assert.Equal(t, step.StatusSkip, got["turn"])
	assert.Equal(t, step.StatusWarn, got["resume_unknown"])
	assert.Contains(t, StepNamed(t, report, "tui_boot").Detail, "workspace_trust")
	assert.True(t, report.OK(), "a parked prompt is reported, not failed")
}

func TestBootStep_ABootWithNoBlockingPromptPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	stepValue := StepNamed(t, report, "tui_boot")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "with no blocking prompt")
	assert.Positive(t, stepValue.Elapsed)
}

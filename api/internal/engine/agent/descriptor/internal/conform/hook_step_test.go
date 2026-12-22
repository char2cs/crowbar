package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestHookStep_AHookPayloadTheDescriptorCannotReadFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "foreign_payload"})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "session_start")
}

func TestHookStep_WithoutATurnAQuietBootIsSkippedNotFailed(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	got := Statuses(report)

	assert.Equal(t, step.StatusSkip, got["hooks"])
	assert.Equal(t, step.StatusSkip, got["turn"])
	assert.True(t, report.OK())
}

func TestHookStep_WithATurnASilentCLIFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot", Turn: true, TurnWindow: shortTurn})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Equal(t, "no hook ever reached the relay", stepValue.Detail)
}

func TestHookStep_EveryDeliveredHookIsNamedOnce(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Equal(t, "delivered and parsed: session_start, user_prompt, turn_stop", stepValue.Detail)
}

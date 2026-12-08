package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestHookStep_AHookPayloadTheDescriptorCannotReadFails(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "foreign_payload"})

	step := stepNamed(t, report, "hooks")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Contains(t, step.Detail, "session_start")
}

func TestHookStep_WithoutATurnAQuietBootIsSkippedNotFailed(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "quiet_boot"})

	got := statuses(report)

	assert.Equal(t, conform.StatusSkip, got["hooks"])
	assert.Equal(t, conform.StatusSkip, got["turn"])
	assert.True(t, report.OK())
}

func TestHookStep_WithATurnASilentCLIFails(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "quiet_boot", turn: true, turnWindow: shortTurn})

	step := stepNamed(t, report, "hooks")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Equal(t, "no hook ever reached the relay", step.Detail)
}

func TestHookStep_EveryDeliveredHookIsNamedOnce(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", turn: true})

	step := stepNamed(t, report, "hooks")

	assert.Equal(t, conform.StatusPass, step.Status)
	assert.Equal(t, "delivered and parsed: session_start, user_prompt, turn_stop", step.Detail)
}

package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestFlagsStep_ADeclaredFlagTheHelpDoesNotMentionIsAWarning(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	stepValue := StepNamed(t, report, "flags")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "--fake-tui")
	assert.NotContains(t, stepValue.Detail, "--resume")
	assert.True(t, report.OK())
}

func TestFlagsStep_EveryDeclaredFlagInTheHelpPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "flags")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Equal(t, "every declared flag is documented", stepValue.Detail)
}

package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestFlagsStep_ADeclaredFlagTheHelpDoesNotMentionIsAWarning(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "quiet_boot"})

	step := stepNamed(t, report, "flags")

	assert.Equal(t, conform.StatusWarn, step.Status)
	assert.Contains(t, step.Detail, "--fake-tui")
	assert.NotContains(t, step.Detail, "--resume")
	assert.True(t, report.OK())
}

func TestFlagsStep_EveryDeclaredFlagInTheHelpPasses(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy"})

	step := stepNamed(t, report, "flags")

	assert.Equal(t, conform.StatusPass, step.Status)
	assert.Equal(t, "every declared flag is documented", step.Detail)
}

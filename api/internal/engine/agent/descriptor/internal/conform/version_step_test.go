package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestVersionStep_AVersionOutsideTheDeclaredRangeFails(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", edit: func(doc string) string {
		return doc + "protocol_version: { min: \"2.0.0\" }\n"
	}})

	step := stepNamed(t, report, "version")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Contains(t, step.Detail, "below 2.0.0")
}

func TestVersionStep_ACLIThatPrintsNoVersionNumberIsAWarning(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "no_version"})

	step := stepNamed(t, report, "version")

	assert.Equal(t, conform.StatusWarn, step.Status)
	assert.Contains(t, step.Detail, "no version number in: fakecli dev")
	assert.True(t, report.OK())
}

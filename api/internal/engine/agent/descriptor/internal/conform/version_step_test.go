package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestVersionStep_AVersionOutsideTheDeclaredRangeFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return doc + "protocol_version: { min: \"2.0.0\" }\n"
	}})

	stepValue := StepNamed(t, report, "version")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "below 2.0.0")
}

func TestVersionStep_ACLIThatPrintsNoVersionNumberIsAWarning(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "no_version"})

	stepValue := StepNamed(t, report, "version")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "no version number in: fakecli dev")
	assert.True(t, report.OK())
}

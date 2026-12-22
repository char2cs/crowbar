package conform_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const shortTurn = 500 * time.Millisecond

func TestTurnStep_ATurnIsSkippedUnlessRequested(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "--turn")
}

func TestTurnStep_ATurnThatReportsTurnStopPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Positive(t, stepValue.Elapsed)
}

func TestTurnStep_ATurnThatNeverReportsTurnStopFailsAtTheTimeout(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "turn_hooks_missing", Turn: true, TurnWindow: shortTurn})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "no turn_stop within 500ms")
	assert.False(t, report.OK())
}
